package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/artalkjs/artalk/v2/internal/auth"
	"github.com/artalkjs/artalk/v2/internal/cache"
	"github.com/artalkjs/artalk/v2/internal/config"
	"github.com/artalkjs/artalk/v2/internal/core"
	"github.com/artalkjs/artalk/v2/internal/dao"
	"github.com/artalkjs/artalk/v2/internal/db"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/internal/i18n"
	"github.com/artalkjs/artalk/v2/server/common"
	"github.com/artalkjs/artalk/v2/server/handler"
	"github.com/artalkjs/artalk/v2/server/middleware/limiter"
	"github.com/gofiber/fiber/v2"
	"github.com/markbates/goth"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Some legacy query paths return data even when a preload fails. Count SQL
// errors as well as checking responses so compatibility failures cannot hide.
type compatibilitySQLLogger struct {
	logger.Interface
	failures atomic.Int32
}

var errCompatibilityNotify = errors.New("simulated notification failure")

func (l *compatibilitySQLLogger) Trace(ctx context.Context, begin time.Time, query func() (string, int64), err error) {
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) && !errors.Is(err, errCompatibilityNotify) {
		l.failures.Add(1)
	}
	l.Interface.Trace(ctx, begin, query, err)
}

// Minimal pre-upgrade tables, without the new security fields.
type compatibilityComment struct {
	gorm.Model
	Content        string
	PageKey        string `gorm:"size:255"`
	SiteName       string `gorm:"size:255"`
	UserID, RootID uint
	IsPending      bool
}

type compatibilityChallenge struct {
	gorm.Model
	Email     string `gorm:"index;size:255"`
	Code      string
	ExpiresAt time.Time
	IP, UA    string
}

// Opt in with ARTALK_TEST_DB_TYPE and ARTALK_TEST_DB_DSN against a disposable
// database. A unique table prefix isolates each run; cleanup touches only it.
func TestDatabaseCompatibility(t *testing.T) {
	kind, dsn := os.Getenv("ARTALK_TEST_DB_TYPE"), os.Getenv("ARTALK_TEST_DB_DSN")
	if kind == "" {
		t.Skip("external database not configured")
	}
	require.NotEmpty(t, dsn)
	prefix := fmt.Sprintf("compat_%x_", time.Now().UnixNano())
	database, err := db.NewDB(config.DBConf{Type: config.DBType(kind), Dsn: dsn, TablePrefix: prefix})
	require.NoError(t, err)
	sqlLog := &compatibilitySQLLogger{Interface: database.Logger}
	database.Logger = sqlLog
	t.Cleanup(func() {
		for _, model := range []any{&entity.Notify{}, &entity.Vote{}, &entity.Comment{}, &entity.UserEmailVerify{}, &entity.AuthIdentity{}, &entity.Page{}, &entity.Site{}, &entity.User{}} {
			require.NoError(t, database.Migrator().DropTable(model))
		}
		require.NoError(t, db.CloseDB(database))
	})
	t.Cleanup(func() { require.Zero(t, sqlLog.failures.Load(), "unexpected SQL errors") })
	commentTable, challengeTable := prefix+"comments", prefix+"user_email_verifies"
	require.NoError(t, database.Table(commentTable).AutoMigrate(&compatibilityComment{}))
	require.NoError(t, database.Table(challengeTable).AutoMigrate(&compatibilityChallenge{}))
	legacy := compatibilityComment{Content: "Legacy pending", IsPending: true}
	challenge := compatibilityChallenge{Email: "Guest@example.com", Code: "123456", ExpiresAt: time.Now().Add(5 * time.Minute)}
	require.NoError(t, database.Table(commentTable).Create(&legacy).Error)
	require.NoError(t, database.Table(challengeTable).Create(&challenge).Error)
	d := dao.NewDao(database)
	app := core.NewApp(&config.Config{AppKey: "database-compatibility-test", LoginTimeout: 3600})
	app.SetDao(d)
	router := fiber.New()
	handler.CommentGet(app, router)
	handler.CommentList(app, router)
	handler.CommentUpdate(app, router)
	handler.NotifyList(app, router)
	handler.NotifyReadAll(app, router)
	handler.PageList(app, router)

	t.Run("migration", func(t *testing.T) {
		var comment entity.Comment
		var code entity.UserEmailVerify
		require.NoError(t, database.First(&comment, legacy.ID).Error)
		require.NoError(t, database.First(&code, challenge.ID).Error)
		require.Empty(t, comment.GuestTokenHash)
		require.True(t, comment.IsPending)
		require.Zero(t, code.Attempts)
		require.NoError(t, database.Model(&comment).Update("guest_token_hash", guestHash(guestA)).Error)
		require.NoError(t, database.Model(&code).Update("attempts", 3).Error)
		// Exercise the draft-column rename and repeat migration on every dialect.
		migrator := database.Migrator()
		index := database.NamingStrategy.IndexName(commentTable, "guest_token_hash")
		oldIndex := database.NamingStrategy.IndexName(commentTable, "guest_key_hash")
		require.NoError(t, migrator.RenameColumn(&entity.Comment{}, "guest_token_hash", "guest_key_hash"))
		require.NoError(t, migrator.RenameIndex(&entity.Comment{}, index, oldIndex))
		d.MigrateModels()
		d.MigrateModels()
		require.True(t, migrator.HasIndex(&entity.Comment{}, index))
		require.False(t, migrator.HasColumn(&entity.Comment{}, "guest_key_hash"))
		require.NoError(t, database.First(&comment, legacy.ID).Error)
		require.NoError(t, database.First(&code, challenge.ID).Error)
		require.Equal(t, guestHash(guestA), comment.GuestTokenHash)
		require.Equal(t, 3, code.Attempts)
		// Restore an unclaimed historical comment for the ownership checks below.
		require.NoError(t, database.Model(&comment).Update("guest_token_hash", "").Error)
	})

	site := d.NewSite("Compat", "https://example.test")
	user, err := d.NewUser("Visitor", "guest@example.com", "")
	require.NoError(t, err)
	admin, err := d.NewUser("Admin", "admin@example.com", "")
	require.NoError(t, err)
	require.NoError(t, database.Model(&admin).Update("is_admin", true).Error)
	adminToken, err := common.LoginGetUserToken(admin, app.Conf().AppKey, 60)
	require.NoError(t, err)
	page := d.NewPage("/post", "", site.Name)
	require.False(t, d.NewPage("/empty", "", site.Name).IsEmpty())
	parentA := entity.Comment{Content: "A", PageKey: page.Key, SiteName: site.Name, UserID: user.ID, IsPending: true, GuestTokenHash: guestHash(guestA)}
	parentB := parentA
	parentB.GuestTokenHash = guestHash(guestB)
	require.NoError(t, database.Create(&parentA).Error)
	require.NoError(t, database.Create(&parentB).Error)
	reply := entity.Comment{Content: "Reply", PageKey: page.Key, SiteName: site.Name, UserID: admin.ID, Rid: parentA.ID}
	require.NoError(t, database.Create(&reply).Error)
	owned := entity.Notify{UserID: user.ID, CommentID: reply.ID, Key: "owner"}
	adminCopy := entity.Notify{UserID: admin.ID, CommentID: reply.ID, Key: "admin"}
	require.NoError(t, database.Create(&owned).Error)
	require.NoError(t, database.Create(&adminCopy).Error)

	t.Run("guest comments honor the resolved database user", func(t *testing.T) {
		const name = "Ádmin"
		if d.FindUser(name, admin.Email).ID != admin.ID {
			t.Skip("database distinguishes accented names")
		}
		r := fiber.New()
		r.Use(limiter.ActionLimitMiddleware(app, limiter.ActionLimitConf{}))
		handler.CommentCreate(app, r)
		p := handler.ParamsCommentCreate{Name: name, Email: admin.Email, Content: "Comment", SiteName: site.Name, PageKey: "/admin-identity"}
		flowRequest(t, r, "POST", "/comments", p, "", http.StatusForbidden)
		require.True(t, d.FindPage(p.PageKey, site.Name).IsEmpty())
	})
	t.Run("anonymous comment write transaction", func(t *testing.T) {
		r := fiber.New()
		r.Use(limiter.ActionLimitMiddleware(app, limiter.ActionLimitConf{}))
		handler.CommentCreate(app, r)
		// Reach the guarded insert, then force rollback to avoid background jobs.
		reachedInsert := false
		require.NoError(t, database.Callback().Create().Before("gorm:create").Register("test:comment_transaction", func(tx *gorm.DB) {
			if tx.Statement.Schema != nil && tx.Statement.Schema.Name == "Comment" {
				reachedInsert = true
				tx.AddError(errCompatibilityNotify)
			}
		}))
		defer database.Callback().Create().Remove("test:comment_transaction")
		flowRequest(t, r, http.MethodPost, "/comments", handler.ParamsCommentCreate{
			Name: user.Name, Email: user.Email, Content: "Transaction test", PageKey: page.Key, SiteName: site.Name,
		}, "", http.StatusInternalServerError)
		require.True(t, reachedInsert)
		var count int64
		require.NoError(t, database.Model(&entity.Comment{}).Where("content = ?", "Transaction test").Count(&count).Error)
		require.Zero(t, count)
	})

	t.Run("reply site matching follows database collation", func(t *testing.T) {
		name := strings.ToLower(site.Name)
		if d.FindSite(name).ID != site.ID {
			t.Skip("database treats site names as case-sensitive")
		}
		r := fiber.New()
		r.Use(limiter.ActionLimitMiddleware(app, limiter.ActionLimitConf{}))
		handler.CommentCreate(app, r)
		for _, pair := range [][2]string{{site.Name, name}, {name, site.Name}} {
			require.NoError(t, database.Model(&parentA).Update("site_name", pair[0]).Error)
			response := flowRequest(t, r, http.MethodPost, "/comments", handler.ParamsCommentCreate{
				Name: "Reader", Email: "reader@example.org", Content: "Reply", PageKey: page.Key, SiteName: pair[1], Rid: parentA.ID,
			}, "", http.StatusBadRequest)
			var failure map[string]any
			require.NoError(t, json.Unmarshal(response, &failure))
			require.Equal(t, i18n.T("Cannot reply to this comment"), failure["msg"])
		}
		require.NoError(t, database.Model(&parentA).Update("site_name", site.Name).Error)
	})

	t.Run("social identities use exact provider subjects", func(t *testing.T) {
		profile := auth.SocialUser{User: goth.User{Provider: "discord", Name: admin.Name, Email: admin.Email}, RemoteUID: "Reader"}
		first, err := auth.FindOrCreateSocialIdentity(d, profile)
		require.NoError(t, err)
		require.NotEqual(t, admin.ID, first.UserID)
		profile.RemoteUID = "reader"
		second, err := auth.FindOrCreateSocialIdentity(d, profile)
		require.NoError(t, err)
		require.NotEqual(t, first.UserID, second.UserID)
		again, err := auth.FindOrCreateSocialIdentity(d, profile)
		require.NoError(t, err)
		require.Equal(t, second.ID, again.ID)
	})

	t.Run("email verification selects the actual mailbox", func(t *testing.T) {
		app.Conf().Auth.Email.Enabled = true
		r := fiber.New()
		r.Use(limiter.ActionLimitMiddleware(app, limiter.ActionLimitConf{}))
		handler.AuthEmailRegister(app, r)
		handler.AuthEmailLogin(app, r)
		first, err := d.NewUser("Reader", "cafe@example.org", "")
		require.NoError(t, err)
		const second = "café@example.org"
		for email, code := range map[string]string{first.Email: "123123", second: "654654"} {
			require.NoError(t, database.Create(&entity.UserEmailVerify{
				Email: email, Code: code, ExpiresAt: time.Now().Add(time.Minute),
			}).Error)
		}
		var login handler.ResponseUserLogin
		registration := handler.RequestAuthEmailRegister{Name: first.Name, Email: second, Password: "password", Code: "654654"}
		require.NoError(t, json.Unmarshal(flowRequest(t, r, "POST", "/auth/email/register", registration, "", 200), &login))
		require.Equal(t, second, login.User.Email)
		require.NotEqual(t, first.ID, login.User.ID)
		require.Equal(t, login.User.ID, d.FindUser(first.Name, second).ID)
		users, err := dao.QueryUsersByEmail(d.DB(), second)
		require.NoError(t, err)
		require.Len(t, users, 1)
		require.Empty(t, d.FindUser(first.Name, first.Email).Password)
		require.NoError(t, json.Unmarshal(flowRequest(t, r, "POST", "/auth/email/login",
			handler.RequestAuthEmailLogin{Email: first.Email, Code: "123123"}, "", 200), &login))
		require.Equal(t, first.ID, login.User.ID)
	})

	t.Run("guest ownership and notification updates", func(t *testing.T) {
		path := fmt.Sprintf("/comments/%d", parentA.ID)
		require.Equal(t, 200, guestRequest(t, router, "GET", path, guestA, "", nil).StatusCode)
		require.Equal(t, 404, guestRequest(t, router, "GET", path, guestB, "", nil).StatusCode)
		require.Equal(t, 404, guestRequest(t, router, "GET", fmt.Sprintf("/comments/%d", legacy.ID), guestA, "", nil).StatusCode)
		resp := guestRequest(t, router, "GET", "/comments?scope=user&type=mine&page_key=_&flat_mode=true&limit=20", guestA, "", nil)
		require.Equal(t, 200, resp.StatusCode)
		var comments handler.ResponseCommentList
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&comments))
		require.Len(t, comments.Comments, 1)
		require.Equal(t, parentA.ID, comments.Comments[0].ID)
		require.Equal(t, "https://example.test/post", comments.Comments[0].PageURL)
		for _, token := range []string{guestA, guestB} {
			resp := guestRequest(t, router, "GET", "/notifies", token, "", nil)
			require.Equal(t, 200, resp.StatusCode)
			var notices handler.ResponseNotifyList
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&notices))
			if token == guestA {
				require.Equal(t, 1, notices.Count)
			} else {
				require.Zero(t, notices.Count)
			}
		}
		require.Equal(t, 200, guestRequest(t, router, "POST", "/notifies/read", guestA, "", nil).StatusCode)
		require.NoError(t, database.First(&owned, owned.ID).Error)
		require.NoError(t, database.First(&adminCopy, adminCopy.ID).Error)
		require.True(t, owned.IsRead)
		require.False(t, adminCopy.IsRead)
	})

	t.Run("approval updates comment and notification", func(t *testing.T) {
		require.NoError(t, database.Model(&reply).Update("is_pending", true).Error)
		path := fmt.Sprintf("/comments/%d", reply.ID)
		update := handler.ParamsCommentUpdate{
			Content: reply.Content, PageKey: reply.PageKey, SiteName: reply.SiteName, Rid: reply.Rid,
		}
		require.NoError(t, database.Callback().Update().Before("gorm:update").Register("test:notify_failure", func(tx *gorm.DB) {
			if tx.Statement.Table == prefix+"notifies" {
				tx.AddError(errCompatibilityNotify)
			}
		}))
		t.Cleanup(func() { database.Callback().Update().Remove("test:notify_failure") })
		flowRequest(t, router, http.MethodPut, path, update, adminToken, http.StatusInternalServerError)
		require.NoError(t, database.First(&reply, reply.ID).Error)
		require.NoError(t, database.First(&owned, owned.ID).Error)
		require.True(t, reply.IsPending)
		require.True(t, owned.IsRead)
		require.NoError(t, database.Callback().Update().Remove("test:notify_failure"))
		flowRequest(t, router, http.MethodPut, path, update, adminToken, http.StatusOK)
		require.NoError(t, database.First(&reply, reply.ID).Error)
		require.NoError(t, database.First(&owned, owned.ID).Error)
		require.False(t, reply.IsPending)
		require.False(t, owned.IsRead)
	})

	t.Run("page filtering and atomic PV", func(t *testing.T) {
		for _, filter := range []string{"", "?has_comments=true", "?has_comments=true&search=POST"} {
			resp := guestRequest(t, router, "GET", "/pages"+filter, "", adminToken, nil)
			require.Equal(t, 200, resp.StatusCode)
			var pages handler.ResponsePageList
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&pages))
			if filter == "" {
				require.EqualValues(t, 2, pages.Total)
			} else {
				require.EqualValues(t, 1, pages.Total)
			}
		}
		require.NoError(t, database.Model(&page).Updates(map[string]any{"pv": nil, "admin_only": true, "title": "Admin title"}).Error)
		var callers sync.WaitGroup
		errs := make(chan error, 8)
		for range 8 {
			callers.Go(func() { snapshot := page; errs <- d.IncrementPagePV(&snapshot) })
		}
		callers.Wait()
		close(errs)
		for err := range errs {
			require.NoError(t, err)
		}
		require.NoError(t, database.First(&page, page.ID).Error)
		require.Equal(t, 8, page.PV)
		require.True(t, page.AdminOnly)
		require.Equal(t, "Admin title", page.Title)
	})

	t.Run("email challenge attempts and single use", func(t *testing.T) {
		router.Post("/verify", func(c *fiber.Ctx) error {
			ok, resp := handler.CheckEmailVerifyCode(app, c, "guest@example.com", c.Query("code"))
			if !ok {
				return resp
			}
			return c.SendStatus(200)
		})
		verify := func(code string) int {
			resp, err := router.Test(httptest.NewRequest(http.MethodPost, "/verify?code="+code, nil), 10000)
			if err != nil {
				return 0
			}
			defer resp.Body.Close()
			return resp.StatusCode
		}
		reset := func() {
			require.NoError(t, database.Model(&entity.UserEmailVerify{}).Where("id = ?", challenge.ID).
				Updates(map[string]any{"code": "123456", "attempts": 0}).Error)
		}
		reset()
		for range 5 {
			require.Equal(t, 400, verify("000000"))
		}
		require.Equal(t, 400, verify("123456"))
		reset()
		var callers sync.WaitGroup
		statuses := make(chan int, 8)
		for range 8 {
			callers.Go(func() { statuses <- verify("123456") })
		}
		callers.Wait()
		close(statuses)
		accepted := 0
		for status := range statuses {
			require.Contains(t, []int{200, 400}, status)
			if status == 200 {
				accepted++
			}
		}
		require.Equal(t, 1, accepted)
	})

	t.Run("title updates preserve edits and deletion", func(t *testing.T) {
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("<title>Fetched title</title>"))
		}))
		defer target.Close()
		page := d.NewPage(target.URL+"/post", "", site.Name)
		require.NoError(t, database.Model(&entity.Page{}).Where("id = ?", page.ID).
			Updates(map[string]any{"title": "Manual title", "pv": 70, "admin_only": true}).Error)
		require.NoError(t, d.TryFetchPageFromURL(&page, target.URL))
		require.Equal(t, "Manual title", d.FindPageByID(page.ID).Title)
		for range 2 {
			require.NoError(t, d.FetchPageFromURL(&page, target.URL))
			require.Equal(t, "Fetched title", page.Title)
			require.Equal(t, 70, page.PV)
			require.True(t, page.AdminOnly)
		}
		require.NoError(t, database.Delete(&entity.Page{}, page.ID).Error)
		require.Error(t, d.FetchPageFromURL(&page, target.URL))
		var deleted entity.Page
		require.NoError(t, database.Unscoped().First(&deleted, page.ID).Error)
		require.True(t, deleted.DeletedAt.Valid)
	})

	t.Run("account merge updates cached comment ownership", func(t *testing.T) {
		cached, err := cache.New(config.CacheConf{Type: config.CacheTypeBuiltin})
		require.NoError(t, err)
		d.SetCache(dao.NewCacheAdaptor(cached))
		t.Cleanup(func() { d.SetCache(nil); cached.Close() })
		app.Conf().Auth.Email.Enabled = true
		handler.AuthMergeApply(app, router)
		source, err := d.NewUser("Old profile", "merge@example.org", "")
		require.NoError(t, err)
		target, err := d.NewUser("New profile", source.Email, "")
		require.NoError(t, err)
		comment := entity.Comment{Content: "Moved comment", UserID: source.ID, SiteName: site.Name, PageKey: page.Key}
		require.NoError(t, d.CreateComment(&comment))
		require.Equal(t, source.ID, d.FindComment(comment.ID).UserID)
		token, err := common.LoginGetUserToken(target, app.Conf().AppKey, 60)
		require.NoError(t, err)
		flowRequest(t, router, http.MethodPost, "/auth/merge", mergeRequest(t, d, target), token, http.StatusOK)
		require.Equal(t, target.ID, d.FindComment(comment.ID).UserID)

		// Repeat the claim with administrator reauthentication under this dialect and table prefix.
		admin.Password = "compat-admin-password"
		require.NoError(t, d.UpdateUser(&admin))
		guest, err := d.NewUser("Admin guest", admin.Email, "")
		require.NoError(t, err)
		signedUser, err := d.NewUser("Signed author", admin.Email, "")
		require.NoError(t, err)
		signed := entity.Comment{UserID: signedUser.ID, IsVerified: true, Content: "Signed comment"}
		require.NoError(t, d.CreateComment(&signed))
		flowRequest(t, router, http.MethodPost, "/auth/merge", handler.RequestAuthDataMergeApply{UserName: admin.Name, Password: admin.Password}, adminToken, http.StatusOK)
		require.True(t, d.FindUserByID(guest.ID).IsEmpty())
		require.Equal(t, signedUser.ID, d.FindComment(signed.ID).UserID)
	})
}
