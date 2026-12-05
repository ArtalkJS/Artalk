package dao

import (
	"strings"

	"github.com/artalkjs/artalk/v2/internal/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// A social profile may carry an address supplied without proof of ownership.
func (dao *Dao) CanSignInByEmail(user entity.User) (bool, error) {
	if user.VerifiedEmail != "" && strings.ToLower(user.VerifiedEmail) == strings.ToLower(user.Email) {
		return true, nil
	}
	var links int64
	err := dao.db.Model(&entity.AuthIdentity{}).Where("user_id = ?", user.ID).Count(&links).Error
	return links == 0, err
}

func (dao *Dao) FindEmailLoginUser(email string) (entity.User, error) {
	users, err := QueryUsersByEmail(dao.db, email)
	if err != nil {
		return entity.User{}, err
	}
	for _, user := range users {
		ok, err := dao.CanSignInByEmail(user)
		if err != nil {
			return entity.User{}, err
		}
		if ok {
			return user, nil
		}
	}
	return entity.User{}, nil
}

// Only the authenticated caller can receive data. Recheck its role and, for
// administrators, the password hash that was used for reauthentication.
func FindGuestIDsForMerge(db *gorm.DB, user entity.User) ([]uint, error) {
	linkedUsers := db.Model(&entity.AuthIdentity{}).Select("user_id").Where("user_id IS NOT NULL")
	guest := db.Where("(password = '' OR password IS NULL) AND id NOT IN (?)", linkedUsers)
	if user.IsAdmin {
		// A passwordless account may have signed in via email or SSO.
		ownerID := clause.Column{Table: db.NamingStrategy.TableName("User"), Name: "id"}
		signed := db.Model(&entity.Comment{}).Select("1").Where("user_id = ? AND is_verified = ?", ownerID, true)
		guest = guest.Where("NOT EXISTS (?)", signed)
	}

	// Include the caller to recheck its credentials and admins to protect their mailbox.
	query := db.Select("id", "email", "is_admin", "password").
		Where(db.Where("id = ? OR is_admin = ?", user.ID, true).Or(guest))
	profiles, err := QueryUsersByEmail(query, user.Email)
	if err != nil {
		return nil, err
	}
	var guests []uint
	foundCaller := false
	for _, profile := range profiles {
		if profile.IsAdmin && !user.IsAdmin {
			return nil, nil
		}
		if profile.ID == user.ID {
			foundCaller = profile.IsAdmin == user.IsAdmin && (!user.IsAdmin || profile.Password == user.Password)
		} else if !profile.IsAdmin {
			guests = append(guests, profile.ID)
		}
	}
	if !foundCaller {
		return nil, nil
	}
	return guests, nil
}
