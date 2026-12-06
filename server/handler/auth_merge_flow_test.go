package handler_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/artalkjs/artalk/v2/internal/auth"
	"github.com/artalkjs/artalk/v2/internal/cache"
	"github.com/artalkjs/artalk/v2/internal/config"
	"github.com/artalkjs/artalk/v2/internal/dao"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/server/common"
	"github.com/artalkjs/artalk/v2/server/handler"
	"github.com/markbates/goth"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func mergeRequest(t *testing.T, d *dao.Dao, target entity.User) handler.RequestAuthDataMergeApply {
	t.Helper()
	code := entity.UserEmailVerify{Email: target.Email, Code: "654321", ExpiresAt: time.Now().Add(time.Minute)}
	require.NoError(t, d.DB().Create(&code).Error)
	return handler.RequestAuthDataMergeApply{UserName: target.Name, Code: code.Code}
}

func TestMergeMovesGuestDataToTheVerifiedAccount(t *testing.T) {
	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	app.Conf().LoginTimeout = 3600
	handler.AuthMergeCheck(app.App, router)
	app.Conf().Auth.Email.Enabled = true
	handler.AuthMergeApply(app.App, router)
	handler.UserInfo(app.App, router)

	d := app.Dao()
	cached, err := cache.New(config.CacheConf{Type: config.CacheTypeBuiltin})
	require.NoError(t, err)
	t.Cleanup(cached.Close)
	d.SetCache(dao.NewCacheAdaptor(cached))
	const email = "merge@example.org"
	source, err := d.NewUser("Old profile", email, "")
	require.NoError(t, err)
	// A provider email alone does not authorize access to existing guest data.
	identity, err := auth.FindOrCreateSocialIdentity(d, auth.SocialUser{
		User: goth.User{Provider: "fixture", Name: "Preferred profile", Email: email}, RemoteUID: "merge-reader",
	})
	require.NoError(t, err)
	target := d.FindUserByID(identity.UserID)
	require.Equal(t, email, target.Email)
	require.Equal(t, source.ID, d.FindUser(source.Name, email).ID)
	profiles := d.FindUsersByEmail(email)
	require.Len(t, profiles, 2)
	comment := entity.Comment{UserID: source.ID, Content: "Comment to keep", SiteName: "Site A", PageKey: "/test/1000.html"}
	require.NoError(t, d.CreateComment(&comment))
	unrelated := entity.Comment{UserID: 1001, Content: "Unrelated cache entry"}
	require.NoError(t, d.CreateComment(&unrelated))
	require.NoError(t, d.DB().Model(&unrelated).UpdateColumn("content", "Changed directly").Error)
	require.Equal(t, "Unrelated cache entry", d.FindComment(unrelated.ID).Content)
	notify := d.NewNotify(source.ID, comment.ID)
	require.NotZero(t, notify.ID)
	vote := entity.Vote{UserID: source.ID, TargetID: comment.ID, Type: entity.VoteTypeCommentUp}
	require.NoError(t, d.DB().Create(&vote).Error)

	oldToken, err := common.LoginGetUserToken(target, app.Conf().AppKey, 60)
	require.NoError(t, err)
	var check handler.ResponseAuthDataMergeCheck
	app.Conf().Auth.Email.Enabled = false
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodGet, "/auth/merge", nil, oldToken, http.StatusOK), &check))
	require.False(t, check.NeedMerge)
	flowRequest(t, router, http.MethodPost, "/auth/merge", handler.RequestAuthDataMergeApply{UserName: target.Name, Code: "123456"}, oldToken, http.StatusForbidden)
	app.Conf().Auth.Email.Enabled = true
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodGet, "/auth/merge", nil, oldToken, http.StatusOK), &check))
	require.True(t, check.NeedMerge)
	require.ElementsMatch(t, []string{target.Name}, check.UserNames)

	flowRequest(t, router, http.MethodPost, "/auth/merge", handler.RequestAuthDataMergeApply{UserName: target.Name}, oldToken, http.StatusBadRequest)
	request := mergeRequest(t, d, target)
	wrongCode := request
	wrongCode.Code = "000000"
	flowRequest(t, router, http.MethodPost, "/auth/merge", wrongCode, oldToken, http.StatusBadRequest)
	wrongTarget := request
	wrongTarget.UserName = source.Name
	flowRequest(t, router, http.MethodPost, "/auth/merge", wrongTarget, oldToken, http.StatusForbidden)
	require.Equal(t, source.ID, d.FindComment(comment.ID).UserID)
	flowRequest(t, router, http.MethodPost, "/auth/merge", request, "", http.StatusUnauthorized)
	var result handler.ResponseAuthDataMergeApply
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodPost, "/auth/merge", request, oldToken, http.StatusOK), &result))
	require.EqualValues(t, 1, result.UpdatedComment)
	require.EqualValues(t, 1, result.UpdatedNotify)
	require.EqualValues(t, 1, result.UpdatedVote)
	require.EqualValues(t, 1, result.DeletedUser)
	require.NotEmpty(t, result.UserToken)

	require.Equal(t, target.ID, d.FindComment(comment.ID).UserID)
	require.Equal(t, "Unrelated cache entry", d.FindComment(unrelated.ID).Content)
	require.Equal(t, notify.ID, d.FindNotify(target.ID, comment.ID).ID)
	require.NoError(t, d.DB().First(&vote, vote.ID).Error)
	require.Equal(t, target.ID, vote.UserID)
	require.Equal(t, target.ID, d.FindAuthIdentityByRemoteUID(identity.Provider, identity.RemoteUID).UserID)

	flowRequest(t, router, http.MethodPost, "/auth/merge", request, oldToken, http.StatusBadRequest)
	require.Equal(t, oldToken, result.UserToken)
	require.True(t, d.FindUserByID(source.ID).IsEmpty())
	require.True(t, d.FindUser(source.Name, email).IsEmpty())
	profiles = d.FindUsersByEmail(email)
	require.Len(t, profiles, 1)
	require.Equal(t, target.ID, profiles[0].ID)
	require.NoError(t, json.Unmarshal(flowRequest(t, router, http.MethodGet, "/auth/merge", nil, result.UserToken, http.StatusOK), &check))
	require.False(t, check.NeedMerge)
}

func TestAccountMergeWithoutCacheAvoidsFullCommentScan(t *testing.T) {
	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	app.Conf().Auth.Email.Enabled = true
	handler.AuthMergeApply(app.App, router)
	d := app.Dao()
	d.SetCache(nil)
	source, err := d.NewUser("Source", "scan@example.org", "")
	require.NoError(t, err)
	target, err := d.NewUser("Target", source.Email, "")
	require.NoError(t, err)
	fullScan := false
	require.NoError(t, d.DB().Callback().Query().After("gorm:query").Register("test:full_scan", func(tx *gorm.DB) {
		if tx.Statement.Table == "atk_comments" && !strings.Contains(strings.ToLower(tx.Statement.SQL.String()), "user_id") {
			fullScan = true
		}
	}))
	t.Cleanup(func() { d.DB().Callback().Query().Remove("test:full_scan") })
	token, err := common.LoginGetUserToken(target, app.Conf().AppKey, 60)
	require.NoError(t, err)
	flowRequest(t, router, http.MethodPost, "/auth/merge", mergeRequest(t, d, target), token, http.StatusOK)
	require.False(t, fullScan)
}

func TestAccountMergeRollsBackFailedDataTransfers(t *testing.T) {
	for _, table := range []string{"atk_comments", "atk_notifies", "atk_votes", "atk_users"} {
		t.Run(table, func(t *testing.T) {
			app, router := NewApiTestApp()
			t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
			app.Conf().Auth.Email.Enabled = true
			handler.AuthMergeApply(app.App, router)
			d := app.Dao()
			source, err := d.NewUser("Source", "rollback@example.org", "")
			require.NoError(t, err)
			target, err := d.NewUser("Target", source.Email, "")
			require.NoError(t, err)
			comment := entity.Comment{UserID: source.ID, Content: "Keep ownership"}
			require.NoError(t, d.CreateComment(&comment))
			notify := d.NewNotify(source.ID, comment.ID)
			vote, err := d.NewVote(comment.ID, entity.VoteTypeCommentUp, source.ID, "", "")
			require.NoError(t, err)
			identity := entity.AuthIdentity{UserID: target.ID, Provider: "fixture", RemoteUID: "rollback"}
			require.NoError(t, d.CreateAuthIdentity(&identity))
			fail := func(tx *gorm.DB) {
				if tx.Statement.Table == table {
					tx.AddError(errors.New("merge storage failure"))
				}
			}
			if table == "atk_users" {
				require.NoError(t, d.DB().Callback().Delete().Before("gorm:delete").Register("test:merge_failure", fail))
				t.Cleanup(func() { require.NoError(t, d.DB().Callback().Delete().Remove("test:merge_failure")) })
			} else {
				require.NoError(t, d.DB().Callback().Update().Before("gorm:update").Register("test:merge_failure", fail))
				t.Cleanup(func() { require.NoError(t, d.DB().Callback().Update().Remove("test:merge_failure")) })
			}
			token, err := common.LoginGetUserToken(target, app.Conf().AppKey, 60)
			require.NoError(t, err)
			flowRequest(t, router, "POST", "/auth/merge", mergeRequest(t, d, target), token, 500)
			for _, record := range []any{&comment, &notify, &vote, &identity} {
				require.NoError(t, d.DB().First(record).Error)
			}
			require.Equal(t, source.ID, comment.UserID)
			require.Equal(t, source.ID, notify.UserID)
			require.Equal(t, source.ID, vote.UserID)
			require.Equal(t, target.ID, identity.UserID)
			require.False(t, d.FindUserByID(source.ID).IsEmpty())
		})
	}
}

func TestMergeKeepsProtectedProfilesSeparate(t *testing.T) {
	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	app.Conf().Auth.Email.Enabled = true
	handler.AuthMergeApply(app.App, router)
	handler.AuthMergeCheck(app.App, router)
	d := app.Dao()
	admin := d.FindUserByID(1000)
	reader, err := d.NewUser("Second profile", admin.Email, "")
	require.NoError(t, err)
	identity := entity.AuthIdentity{Provider: "fixture", RemoteUID: "reader", UserID: reader.ID}
	require.NoError(t, d.CreateAuthIdentity(&identity))
	for _, caller := range []entity.User{admin, reader} {
		token, err := common.LoginGetUserToken(caller, app.Conf().AppKey, 60)
		require.NoError(t, err)
		var check handler.ResponseAuthDataMergeCheck
		require.NoError(t, json.Unmarshal(flowRequest(t, router, "GET", "/auth/merge", nil, token, 200), &check))
		require.False(t, check.NeedMerge)
		require.Empty(t, check.UserNames)
		flowRequest(t, router, "POST", "/auth/merge", mergeRequest(t, d, caller), token, 403)
	}
	require.True(t, d.FindUserByID(admin.ID).IsAdmin)
	require.False(t, d.FindUserByID(reader.ID).IsAdmin)
	require.Equal(t, reader.ID, d.FindAuthIdentityByRemoteUID(identity.Provider, identity.RemoteUID).UserID)

	// Protected profiles stay independent even when there is no admin.
	email := "shared@example.org"
	caller, err := d.NewUser("Caller", email, "")
	require.NoError(t, err)
	password, err := d.NewUser("Password", email, "")
	require.NoError(t, err)
	require.NoError(t, d.DB().Model(&password).UpdateColumn("password", "set").Error)
	social, err := d.NewUser("Social", email, "")
	require.NoError(t, err)
	link := entity.AuthIdentity{Provider: "fixture", RemoteUID: "other", UserID: social.ID}
	require.NoError(t, d.CreateAuthIdentity(&link))
	signed, err := d.NewUser("Passwordless reader", email, "")
	require.NoError(t, err)
	comment := entity.Comment{UserID: signed.ID, Content: "Signed-in comment", IsVerified: true}
	require.NoError(t, d.CreateComment(&comment))
	token, err := common.LoginGetUserToken(caller, app.Conf().AppKey, 60)
	require.NoError(t, err)
	flowRequest(t, router, "POST", "/auth/merge", mergeRequest(t, d, caller), token, 403)
	require.Equal(t, signed.ID, d.FindUserByID(signed.ID).ID)
	require.Equal(t, signed.ID, d.FindComment(comment.ID).UserID)
	require.Equal(t, password.ID, d.FindUserByID(password.ID).ID)
	require.Equal(t, social.ID, d.FindAuthIdentityByRemoteUID(link.Provider, link.RemoteUID).UserID)
}

func TestAdministratorClaimsOnlyGuestActivityWithCurrentPassword(t *testing.T) {
	app, router := NewApiTestApp()
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	app.Conf().Auth.Email.Enabled = false
	handler.AuthMergeCheck(app.App, router)
	handler.AuthMergeApply(app.App, router)
	d := app.Dao()
	admin := d.FindUserByID(1000)
	require.NoError(t, admin.SetPasswordEncrypt("admin password"))
	require.NoError(t, d.UpdateUser(&admin))
	token, err := common.LoginGetUserToken(admin, app.Conf().AppKey, 60)
	require.NoError(t, err)
	newUser := func(name, email string) entity.User {
		u, err := d.NewUser(name, email, "")
		require.NoError(t, err)
		return u
	}
	guest := newUser("Guest", strings.ToUpper(admin.Email))
	otherAdmin := newUser("Other admin", admin.Email)
	otherAdmin.IsAdmin = true
	require.NoError(t, d.UpdateUser(&otherAdmin))
	binding, err := auth.FindOrCreateSocialIdentity(d, auth.SocialUser{
		User: goth.User{Provider: "fixture", Name: "Social login", Email: admin.Email}, RemoteUID: "keep",
	})
	require.NoError(t, err)
	linked := d.FindUserByID(binding.UserID)
	require.Equal(t, admin.Email, linked.Email)
	require.False(t, linked.IsAdmin)
	protected := newUser("Password login", admin.Email)
	require.NoError(t, protected.SetPasswordEncrypt("other password"))
	require.NoError(t, d.UpdateUser(&protected))
	other := newUser("Other mailbox", "other@example.org")
	author := newUser("Passwordless sign-in", admin.Email)
	signed := entity.Comment{UserID: author.ID, Content: "Signed", IsVerified: true}
	require.NoError(t, d.CreateComment(&signed))
	comment := entity.Comment{UserID: guest.ID, Content: "Guest comment"}
	require.NoError(t, d.CreateComment(&comment))
	notify := d.NewNotify(guest.ID, comment.ID)
	vote, err := d.NewVote(comment.ID, entity.VoteTypeCommentUp, guest.ID, "", "")
	require.NoError(t, err)

	// The same mailbox and a valid email code do not authorize another session.
	app.Conf().Auth.Email.Enabled = true
	readerToken, err := common.LoginGetUserToken(linked, app.Conf().AppKey, 60)
	require.NoError(t, err)
	flowRequest(t, router, "POST", "/auth/merge", mergeRequest(t, d, linked), readerToken, 403)
	app.Conf().Auth.Email.Enabled = false

	// A password rotated after reauthentication invalidates that proof.
	stale := admin
	stale.Password = "previous hash"
	guests, err := dao.FindGuestIDsForMerge(d.DB(), stale)
	require.NoError(t, err)
	require.Empty(t, guests)

	var check handler.ResponseAuthDataMergeCheck
	require.NoError(t, json.Unmarshal(flowRequest(t, router, "GET", "/auth/merge", nil, token, 200), &check))
	require.True(t, check.NeedMerge)
	require.Equal(t, []string{admin.Name}, check.UserNames)
	for _, req := range []handler.RequestAuthDataMergeApply{
		{UserName: admin.Name}, mergeRequest(t, d, admin),
		{UserName: admin.Name, Password: "other password"},
		{UserName: otherAdmin.Name, Password: "admin password"},
	} {
		flowRequest(t, router, "POST", "/auth/merge", req, token, 403)
		require.Equal(t, guest.ID, d.FindComment(comment.ID).UserID)
	}

	req := handler.RequestAuthDataMergeApply{UserName: admin.Name, Password: "admin password"}
	var result handler.ResponseAuthDataMergeApply
	require.NoError(t, json.Unmarshal(flowRequest(t, router, "POST", "/auth/merge", req, token, 200), &result))
	require.Equal(t, token, result.UserToken)
	require.EqualValues(t, 1, result.DeletedUser)
	require.True(t, d.FindUserByID(guest.ID).IsEmpty())
	moved := d.FindComment(comment.ID)
	require.Equal(t, admin.ID, moved.UserID)
	require.False(t, moved.IsVerified)
	require.Equal(t, admin.BadgeName, d.BuildCommentDTO(&moved).BadgeName)
	require.Equal(t, notify.ID, d.FindNotify(admin.ID, comment.ID).ID)
	require.NoError(t, d.DB().First(&vote, vote.ID).Error)
	require.Equal(t, admin.ID, vote.UserID)
	for _, u := range []entity.User{admin, otherAdmin, linked, protected, other, author} {
		stored := d.FindUserByID(u.ID)
		require.Equal(t, u.ID, stored.ID)
		require.Equal(t, u.IsAdmin, stored.IsAdmin)
		require.Equal(t, u.Password, stored.Password)
	}
	require.Equal(t, author.ID, d.FindComment(signed.ID).UserID)
	require.Equal(t, linked.ID, d.FindAuthIdentityByRemoteUID(binding.Provider, binding.RemoteUID).UserID)
	require.NoError(t, json.Unmarshal(flowRequest(t, router, "GET", "/auth/merge", nil, token, 200), &check))
	require.False(t, check.NeedMerge)
}
