package handler

import (
	"strings"

	"github.com/artalkjs/artalk/v2/internal/core"
	"github.com/artalkjs/artalk/v2/internal/dao"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/internal/utils"
	"github.com/artalkjs/artalk/v2/server/common"
	"github.com/gofiber/fiber/v2"
)

type ResponseAuthDataMergeCheck struct {
	NeedMerge bool     `json:"need_merge"`
	UserNames []string `json:"user_names"`
}

// @Id           CheckDataMerge
// @Summary      Check data merge
// @Description  Check whether guest data can be claimed by the signed-in account.
// @Tags         Auth
// @Security     ApiKeyAuth
// @Success      200  {object}  ResponseAuthDataMergeCheck
// @Failure      400  {object}  Map{msg=string}
// @Failure      500  {object}  Map{msg=string}
// @Produce      json
// @Router       /auth/merge  [get]
func AuthMergeCheck(app *core.App, router fiber.Router) {
	router.Get("/auth/merge", common.LoginGuard(app, func(c *fiber.Ctx, user entity.User) error {
		result := ResponseAuthDataMergeCheck{UserNames: []string{}}
		if canClaimGuestData(app, user) {
			guests, err := dao.FindGuestIDsForMerge(app.Dao().DB(), user)
			if err != nil {
				return common.RespError(c, 500, "Failed to check guest profiles")
			}
			if len(guests) > 0 {
				result.NeedMerge = true
				result.UserNames = []string{user.Name}
			}
		}
		return common.RespData(c, result)
	}))
}

func canClaimGuestData(app *core.App, user entity.User) bool {
	if !utils.ValidateContactEmail(user.Email) {
		return false
	}
	if user.IsAdmin {
		return strings.TrimSpace(user.Password) != ""
	}
	return app.Conf().Auth.Email.Enabled
}
