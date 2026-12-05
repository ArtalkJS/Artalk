package auth_test

import (
	"errors"
	"testing"
	"time"

	"github.com/artalkjs/artalk/v2/internal/auth"
	"github.com/artalkjs/artalk/v2/internal/config"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/test"
	"github.com/markbates/goth"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestSocialRegistrationRejectsIncompleteProfilesAndStorageFailures(t *testing.T) {
	app, err := test.NewTestApp()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	for _, profile := range []auth.SocialUser{
		{User: goth.User{Name: "Reader", Email: "reader@example.org"}, RemoteUID: "42"},
		{User: goth.User{Provider: "github", Name: "Reader", Email: "reader@example.org"}},
		{User: goth.User{Provider: "github", Email: "reader@example.org"}, RemoteUID: "42"},
		{User: goth.User{Provider: "github", Name: "Reader"}, RemoteUID: "42"},
		{User: goth.User{Provider: "github", Name: "Reader", Email: "not-an-email"}, RemoteUID: "42"},
	} {
		identity, err := auth.RegisterSocialUser(app.Dao(), profile)
		require.Error(t, err)
		require.True(t, identity.IsEmpty())
	}
	profile := auth.SocialUser{User: goth.User{
		Provider: "github", UserID: "remote-reader", Name: "Reader", Email: "reader@example.org",
		AccessToken: "test-token", ExpiresAt: time.Now().UTC().Add(time.Hour).Truncate(time.Second),
	}, RemoteUID: "remote-reader"}
	for _, table := range []string{"atk_users", "atk_auth_identities"} {
		t.Run(table, func(t *testing.T) {
			const callback = "test:social_registration_failure"
			require.NoError(t, app.Dao().DB().Callback().Create().Before("gorm:create").Register(callback, func(tx *gorm.DB) {
				if tx.Statement.Table == table {
					tx.AddError(errors.New("registration storage unavailable"))
				}
			}))
			t.Cleanup(func() { require.NoError(t, app.Dao().DB().Callback().Create().Remove(callback)) })
			identity, err := auth.RegisterSocialUser(app.Dao(), profile)
			require.ErrorContains(t, err, "registration storage unavailable")
			require.True(t, identity.IsEmpty())
			var count int64
			require.NoError(t, app.Dao().DB().Model(&entity.AuthIdentity{}).Where("remote_uid = ?", profile.RemoteUID).Count(&count).Error)
			require.Zero(t, count)
			require.NoError(t, app.Dao().DB().Model(&entity.User{}).Where("name = ?", profile.Name).Count(&count).Error)
			require.Zero(t, count, "a failed registration must not leave a user behind")
		})
	}
	identity, err := auth.RegisterSocialUser(app.Dao(), profile)
	require.NoError(t, err)
	require.Equal(t, profile.ExpiresAt, *identity.ExpiresAt)
	require.Equal(t, profile.AccessToken, app.Dao().FindAuthIdentityByRemoteUID(profile.Provider, profile.RemoteUID).Token)
	require.False(t, app.Dao().FindUserByID(identity.UserID).IsAdmin)
}

func TestSocialRegistrationUsesTheProviderIdentity(t *testing.T) {
	app, err := test.NewTestApp()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	d := app.Dao()
	admin := d.FindUserByID(1000)
	reader := d.FindUserByID(1001)
	for _, tc := range []struct {
		name  string
		owner entity.User
	}{
		{"existing admin", admin},
		{"existing reader", reader},
		{"same admin mailbox", entity.User{Name: "Different name", Email: admin.Email}},
		{"new mailbox", entity.User{Name: "new", Email: "new@example.org"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			profile := auth.SocialUser{User: goth.User{Provider: "discord", UserID: tc.name, Name: tc.owner.Name, Email: tc.owner.Email}, RemoteUID: tc.name}
			identity, err := auth.RegisterSocialUser(d, profile)
			require.NoError(t, err)
			user := d.FindUserByID(identity.UserID)
			require.False(t, user.IsAdmin)
			require.NotEqual(t, tc.owner.ID, user.ID)
			require.Equal(t, tc.owner.Email, user.Email)
			if tc.owner.ID != 0 {
				require.Equal(t, tc.owner.ID, d.FindUser(tc.owner.Name, tc.owner.Email).ID)
			}
			require.Equal(t, identity.ID, d.FindAuthIdentityByRemoteUID(profile.Provider, profile.RemoteUID).ID)
		})
	}
}

func TestSocialLoginWithPlaceholderEmail(t *testing.T) {
	app, err := test.NewTestApp()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	for _, input := range []goth.User{
		{Provider: "steam", UserID: "42", Email: "No email is provided by the Steam API"},
		{Provider: "github", UserID: "42", RawData: map[string]any{"email": nil}},
	} {
		t.Run(input.Provider, func(t *testing.T) {
			profile, err := auth.GetSocialUser(input, &config.AuthConf{})
			require.NoError(t, err)
			first, err := auth.RegisterSocialUser(app.Dao(), profile)
			require.NoError(t, err)
			user := app.Dao().FindUserByID(first.UserID)
			require.Equal(t, "42@"+input.Provider+".com", user.Email)
			require.Equal(t, first.UserID, app.Dao().FindAuthIdentityByRemoteUID(profile.Provider, profile.RemoteUID).UserID)
		})
	}
}
