package dao

import (
	"fmt"
	"time"

	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/internal/log"
	"gorm.io/gorm"
)

// 更新评论
func (dao *Dao) UpdateComment(comment *entity.Comment) error {
	err := dao.DB().Save(comment).Error
	if err != nil {
		log.Error("Update Comment error: ", err)
		return err
	}
	// 更新缓存
	dao.CacheAction(func(cache *DaoCache) {
		cache.CommentCacheSave(comment)
	})
	return nil
}

func (dao *Dao) UpdateSite(site *entity.Site) error {
	err := dao.DB().Save(site).Error
	if err != nil {
		log.Error("Update Site error: ", err)
		return err
	}
	dao.CacheAction(func(cache *DaoCache) {
		cache.SiteCacheSave(site)
	})
	return nil
}

func (dao *Dao) UpdateUser(user *entity.User) error {
	var previous entity.User
	if dao.cache != nil {
		if err := dao.DB().Select("id", "name", "email").First(&previous, user.ID).Error; err != nil {
			return err
		}
	}
	result := dao.DB().Select("*").Updates(user)
	if result.Error != nil {
		log.Error("Update User error: ", result.Error)
		return result.Error
	}
	if result.RowsAffected == 0 {
		// Some drivers report zero when an existing row is unchanged.
		if err := dao.DB().Select("id").First(&entity.User{}, user.ID).Error; err != nil {
			return err
		}
	}
	dao.CacheAction(func(cache *DaoCache) {
		cache.UserCacheDel(&previous)
		cache.UserCacheDel(user)
		cache.UserCacheSave(user)
	})
	return nil
}

// UpdateGuestProfile writes only the fields a guest can change by posting a comment.
func (dao *Dao) UpdateGuestProfile(user *entity.User) error {
	guest := dao.db.Model(&entity.User{}).Where("id = ? AND (is_admin = ? OR is_admin IS NULL)", user.ID, false).
		Where("LOWER(name) = LOWER(?) AND LOWER(email) = LOWER(?)", user.Name, user.Email)
	result := guest.Select("name", "email", "link", "last_ip", "last_ua").Updates(user)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		// Some drivers report zero for an unchanged row.
		return guest.Select("id").Take(&entity.User{}).Error
	}
	dao.CacheAction(func(cache *DaoCache) { cache.UserCacheDel(user) })
	return nil
}

func (dao *Dao) UpdatePage(page *entity.Page) error {
	err := dao.DB().Save(page).Error
	if err != nil {
		log.Error("Update Page error: ", err)
		return err
	}
	dao.CacheAction(func(cache *DaoCache) {
		cache.PageCacheSave(page)
	})
	return nil
}

// IncrementPagePV does not write a potentially stale page snapshot back to the
// database. Atomic increments also preserve views from other server instances.
func (dao *Dao) IncrementPagePV(page *entity.Page) error {
	result := dao.DB().Model(&entity.Page{}).Where("id = ?", page.ID).
		Update("pv", gorm.Expr("COALESCE(pv, 0) + ?", 1))
	dao.CacheAction(func(cache *DaoCache) { cache.PageCacheDel(page) })
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return dao.DB().First(page, page.ID).Error
}

func (dao *Dao) UserNotifyMarkAllAsRead(userID uint) error {
	if userID == 0 {
		return fmt.Errorf("user not found")
	}

	nowTime := time.Now()

	return dao.DB().Model(&entity.Notify{}).Where("user_id = ?", userID).Updates(&entity.Notify{
		IsRead: true,
		ReadAt: &nowTime,
	}).Error
}

func (dao *Dao) UpdateAuthIdentity(authIdentity *entity.AuthIdentity) error {
	err := dao.DB().Save(authIdentity).Error
	if err != nil {
		log.Error("Update AuthIdentity error: ", err)
	}
	// TODO: 更新缓存
	// dao.CacheAction(func(cache *DaoCache) {
	// 	cache.AuthIdentityCacheSave(authIdentity)
	// })
	return err
}
