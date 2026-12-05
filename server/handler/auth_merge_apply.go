package handler

import (
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/artalkjs/artalk/v2/internal/core"
	"github.com/artalkjs/artalk/v2/internal/dao"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/internal/i18n"
	"github.com/artalkjs/artalk/v2/internal/limiter"
	"github.com/artalkjs/artalk/v2/internal/log"
	"github.com/artalkjs/artalk/v2/server/common"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type RequestAuthDataMergeApply struct {
	UserName string `json:"user_name" validate:"required"`                    // The signed-in user's name
	Code     string `json:"code,omitempty" query:"-" validate:"optional"`     // Email verification code for regular users
	Password string `json:"password,omitempty" query:"-" validate:"optional"` // Current password for administrators
}

type ResponseAuthDataMergeApply struct {
	UpdatedComment int64  `json:"update_comments_count"`
	UpdatedNotify  int64  `json:"update_notifies_count"`
	UpdatedVote    int64  `json:"update_votes_count"`
	DeletedUser    int64  `json:"deleted_user_count"`
	UserToken      string `json:"user_token"` // The current session token
}

// @Id           ApplyDataMerge
// @Summary      Apply data merge
// @Description  Move guest activity to the signed-in account after verifying its email code or, for an administrator, its password.
// @Tags         Auth
// @Security     ApiKeyAuth
// @Param        data  body  RequestAuthDataMergeApply  true  "The data"
// @Success      200  {object}  ResponseAuthDataMergeApply
// @Failure      400  {object}  Map{msg=string}
// @Failure      403  {object}  Map{msg=string}
// @Failure      429  {object}  Map{msg=string}
// @Failure      500  {object}  Map{msg=string}
// @Accept       json
// @Produce      json
// @Router       /auth/merge  [post]
func AuthMergeApply(app *core.App, router fiber.Router) {
	passwordAttempts := limiter.NewRateLimiter(5, 100, time.Minute)
	router.Post("/auth/merge", common.LoginGuard(app, func(c *fiber.Ctx, user entity.User) error {
		var p RequestAuthDataMergeApply
		if ok, resp := common.ParamsDecode(c, &p); !ok {
			return resp
		}
		if !canClaimGuestData(app, user) || p.UserName != user.Name {
			return common.RespError(c, 403, "Cannot merge these profiles")
		}
		if user.IsAdmin {
			if p.Password == "" {
				return common.RespError(c, 403, i18n.T("Admin access required"))
			}
			if !passwordAttempts.Allow(strconv.FormatUint(uint64(user.ID), 10)) {
				return common.RespError(c, 429, "Too many password attempts")
			}
			if !user.CheckPassword(p.Password) {
				return common.RespError(c, 403, i18n.T("Password is incorrect"))
			}
		} else if ok, resp := CheckEmailVerifyCode(app, c, user.Email, p.Code); !ok {
			return resp
		}

		result := ResponseAuthDataMergeApply{UserToken: common.GetTokenByReq(c)}
		var guestIDs []uint
		var guests []entity.User
		var comments []entity.Comment
		hasCache := false
		app.Dao().CacheAction(func(*dao.DaoCache) { hasCache = true })
		err := app.Dao().DB().Transaction(func(tx *gorm.DB) error {
			var err error
			guestIDs, err = dao.FindGuestIDsForMerge(tx, user)
			if err != nil {
				return err
			}
			if len(guestIDs) == 0 {
				return fiber.ErrForbidden
			}

			if hasCache {
				for ids := range slices.Chunk(guestIDs, 500) {
					var batch []entity.User
					if err := tx.Select("id", "name", "email").Where("id IN ?", ids).Find(&batch).Error; err != nil {
						return err
					}
					guests = append(guests, batch...)
				}
			}

			if !user.IsAdmin && user.VerifiedEmail != user.Email {
				// This session has proved ownership of both the account and its mailbox.
				if err := tx.Model(&entity.User{}).Where("id = ?", user.ID).Update("verified_email", user.Email).Error; err != nil {
					return err
				}
			}
			// Batch large groups within the drivers' parameter limits.
			for ids := range slices.Chunk(guestIDs, 500) {
				if hasCache {
					var affected []entity.Comment
					if err := tx.Select("id", "rid").Where("user_id IN ?", ids).Find(&affected).Error; err != nil {
						return err
					}
					comments = append(comments, affected...)
				}
				for _, move := range []struct {
					model any
					count *int64
				}{
					{&entity.Comment{}, &result.UpdatedComment},
					{&entity.Notify{}, &result.UpdatedNotify},
					{&entity.Vote{}, &result.UpdatedVote},
				} {
					r := tx.Model(move.model).Where("user_id IN ?", ids).Update("user_id", user.ID)
					if r.Error != nil {
						return r.Error
					}
					*move.count += r.RowsAffected
				}
				r := tx.Unscoped().Where("id IN ?", ids).Delete(&entity.User{})
				if r.Error != nil {
					return r.Error
				}
				result.DeletedUser += r.RowsAffected
			}
			return nil
		}, &sql.TxOptions{Isolation: sql.LevelSerializable})
		if errors.Is(err, fiber.ErrForbidden) {
			return common.RespError(c, 403, "Cannot merge these profiles")
		}
		if err != nil {
			log.Error("Failed to merge guest profiles: ", err)
			return common.RespError(c, 500, "Failed to merge data")
		}
		app.Dao().CacheAction(func(cache *dao.DaoCache) {
			cache.UserCacheDel(&user)
			for i := range guests {
				cache.UserCacheDel(&guests[i])
			}
			for i := range comments {
				cache.CommentCacheDel(&comments[i])
			}
		})
		log.Info("Merged ", result.DeletedUser, " guest profiles into user ", user.ID)
		return common.RespData(c, result)
	}))
}
