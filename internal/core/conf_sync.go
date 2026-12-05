package core

import (
	"strconv"

	"github.com/artalkjs/artalk/v2/internal/dao"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/internal/log"
)

func (app *App) syncFromConf() {
	// Initialize default site
	siteDefault := app.Dao().FindCreateSite(app.Conf().SiteDefault, app.Conf().SiteURL)
	if app.Conf().SiteURL != "" && siteDefault.Urls != app.Conf().SiteURL {
		siteDefault.Urls = app.Conf().SiteURL
		app.Dao().UpdateSite(&siteDefault)
		log.Info("Default Site ", strconv.Quote(app.Conf().SiteDefault),
			" URL has been updated to: ", strconv.Quote(app.Conf().SiteURL))
	}

	// 导入配置文件的管理员用户
	for _, admin := range app.Conf().AdminUsers {
		user := app.Dao().FindUser(admin.Name, admin.Email)
		receiveEmail := true // 默认允许接收邮件
		if admin.ReceiveEmail != nil {
			receiveEmail = *admin.ReceiveEmail
		}
		settings := entity.User{
			Name:         admin.Name,
			Email:        admin.Email,
			Link:         admin.Link,
			Password:     admin.Password,
			BadgeName:    admin.BadgeName,
			BadgeColor:   admin.BadgeColor,
			ReceiveEmail: receiveEmail,
			IsAdmin:      true,
			IsInConf:     true,
		}
		if user.IsEmpty() {
			if err := app.dao.CreateUser(&settings); err != nil {
				log.Error("Could not create configured administrator: ", err)
			}
			continue
		}
		if !user.IsAdmin {
			log.Errorf("Skipping configured administrator %q: nickname and email belong to a non-admin account", admin.Name)
			continue
		}
		// Recheck the role at write time and update only settings owned by the configuration.
		err := app.dao.DB().Model(&entity.User{}).Where("id = ? AND is_admin = ?", user.ID, true).
			Select("name", "email", "link", "password", "badge_name", "badge_color", "receive_email", "is_in_conf").
			Updates(&settings).Error
		if err != nil {
			log.Error("Could not update configured administrator: ", err)
		}
		app.dao.CacheAction(func(c *dao.DaoCache) { c.UserCacheDel(&user) })
	}

	// 清理配置文件中不存在的用户
	// var dbAdminUsers []User
	// lib.DB.Model(&User{}).Where(&User{IsInConf: true}).Find(&dbAdminUsers)
	// for _, dbU := range dbAdminUsers {
	// 	isUserExist := func() bool {
	// 		for _, confU := range app.Conf().AdminUsers {
	// 			// 忽略大小写比较
	// 			if strings.EqualFold(confU.Name, dbU.Name) && strings.EqualFold(confU.Email, dbU.Email) {
	// 				return true
	// 			}
	// 		}
	// 		return false
	// 	}

	// 	if !isUserExist() {
	// 		DelUser(&dbU)
	// 	}
	// }
}
