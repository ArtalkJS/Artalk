package auth

import (
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/artalkjs/artalk/v2/internal/dao"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/internal/utils"
	"gorm.io/gorm"
)

func FindOrCreateSocialIdentity(d *dao.Dao, u SocialUser) (entity.AuthIdentity, error) {
	if u.Provider == "" || u.RemoteUID == "" || u.Name == "" {
		return entity.AuthIdentity{}, fmt.Errorf("incomplete social identity")
	}

	var identity entity.AuthIdentity
	var user entity.User
	err := d.DB().Transaction(func(tx *gorm.DB) error {
		var matches []entity.AuthIdentity
		if err := tx.Where("provider = ? AND remote_uid = ?", u.Provider, u.RemoteUID).Find(&matches).Error; err != nil {
			return err
		}
		// Provider subjects are case-sensitive, even on case-insensitive databases.
		for _, m := range matches {
			if m.Provider == u.Provider && m.RemoteUID == u.RemoteUID {
				if !identity.IsEmpty() && identity.UserID != m.UserID {
					return fmt.Errorf("social identity is linked to multiple users")
				}
				identity = m
			}
		}
		if !identity.IsEmpty() {
			return nil
		}

		email := strings.TrimSpace(u.Email)
		useProviderEmail := utils.ValidateContactEmail(email)
		if useProviderEmail {
			var conflicts int64
			// An older guest profile can be claimed after mailbox verification.
			linked := tx.Model(&entity.AuthIdentity{}).Select("user_id")
			err := tx.Model(&entity.User{}).Where("LOWER(name) = LOWER(?) AND LOWER(email) = LOWER(?)", u.Name, email).
				Where("is_admin = ? OR password <> '' OR id IN (?)", true, linked).Count(&conflicts).Error
			if err != nil {
				return err
			}
			useProviderEmail = conflicts == 0
		}
		if !useProviderEmail {
			email = rand.Text() + "@users.artalk.invalid"
		}
		user = entity.User{Name: u.Name, Email: email}
		if useProviderEmail && providerVerifiedEmail(u) {
			user.VerifiedEmail = email
		}
		if utils.ValidateURL(u.Link) {
			user.Link = u.Link
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		now := time.Now()
		identity = entity.AuthIdentity{Provider: u.Provider, RemoteUID: u.RemoteUID, UserID: user.ID, Token: u.AccessToken, ConfirmedAt: &now}
		if !u.ExpiresAt.IsZero() {
			identity.ExpiresAt = &u.ExpiresAt
		}
		return tx.Create(&identity).Error
	})
	if err != nil {
		return entity.AuthIdentity{}, err
	}
	if !user.IsEmpty() {
		d.CacheAction(func(c *dao.DaoCache) { c.UserCacheDel(&user) })
	}
	return identity, nil
}
