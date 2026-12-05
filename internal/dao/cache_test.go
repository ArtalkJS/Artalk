package dao_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/artalkjs/artalk/v2/internal/dao"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newTestDaoCache(t *testing.T) *dao.DaoCache {
	cache := newTestCache(t)
	return dao.NewCacheAdaptor(cache)
}

func TestNewCacheAdaptor(t *testing.T) {
	cache := newTestDaoCache(t)
	defer cache.Close()

	assert.NotNil(t, cache)
}

func TestCache(t *testing.T) {
	user := entity.User{
		Model: gorm.Model{
			ID: 233,
		},
		Name:     "Artalk",
		Email:    "artalkjs@gmail.com",
		Password: "12345",
	}

	site := entity.Site{
		Model: gorm.Model{
			ID: 123,
		},
		Name: "2333",
	}

	page := entity.Page{
		Model: gorm.Model{
			ID: 343,
		},
		Key:      "/links.html",
		Title:    "Hello World",
		SiteName: site.Name,
	}

	comment := entity.Comment{
		Model: gorm.Model{
			ID: 2321,
		},
		Content:  "abcdefg",
		Rid:      0,
		UserID:   user.ID,
		PageKey:  page.Key,
		SiteName: page.SiteName,
	}

	childComment := entity.Comment{
		Model: gorm.Model{
			ID: 777,
		},
		Content:  "233",
		Rid:      comment.ID,
		UserID:   user.ID,
		PageKey:  page.Key,
		SiteName: page.SiteName,
	}

	tests := []struct {
		name     string
		data     any
		saveFunc func(cache *dao.DaoCache) error
		keys     []string
		delFunc  func(cache *dao.DaoCache) error
	}{
		// User Cache Test
		{
			data: &user,
			saveFunc: func(cache *dao.DaoCache) error {
				return cache.UserCacheSave(&user)
			},
			keys: []string{
				fmt.Sprintf(dao.UserByIDKey, user.ID),
				fmt.Sprintf(dao.UserByNameEmailKey, strings.ToLower(user.Name), strings.ToLower(user.Email)),
			},
			delFunc: func(cache *dao.DaoCache) error {
				cache.UserCacheDel(&user)
				return nil
			},
		},

		// Site Cache Test
		{
			data: &site,
			saveFunc: func(cache *dao.DaoCache) error {
				return cache.SiteCacheSave(&site)
			},
			keys: []string{
				fmt.Sprintf(dao.SiteByIDKey, site.ID),
				fmt.Sprintf(dao.SiteByNameKey, site.Name),
			},
			delFunc: func(cache *dao.DaoCache) error {
				cache.SiteCacheDel(&site)
				return nil
			},
		},

		// Page Cache Test
		{
			data: &page,
			saveFunc: func(cache *dao.DaoCache) error {
				return cache.PageCacheSave(&page)
			},
			keys: []string{
				fmt.Sprintf(dao.PageByIDKey, page.ID),
			},
			delFunc: func(cache *dao.DaoCache) error {
				cache.PageCacheDel(&page)
				return nil
			},
		},

		// Comment Cache Test
		{
			data: &comment,
			saveFunc: func(cache *dao.DaoCache) error {
				return cache.CommentCacheSave(&comment)
			},
			keys: []string{
				fmt.Sprintf(dao.CommentByIDKey, comment.ID),
			},
			delFunc: func(cache *dao.DaoCache) error {
				cache.CommentCacheDel(&comment)
				return nil
			},
		},

		// Child Comment Cache Test
		{
			data: &childComment,
			saveFunc: func(cache *dao.DaoCache) error {
				return cache.CommentCacheSave(&childComment)
			},
			keys: []string{
				fmt.Sprintf(dao.CommentByIDKey, childComment.ID),
			},
			delFunc: func(cache *dao.DaoCache) error {
				cache.CommentCacheDel(&childComment)
				return nil
			},
		},
	}

	for _, tt := range tests {
		for _, key := range tt.keys {
			t.Run(fmt.Sprintf("%T", tt.data)+"/Key="+key, func(t *testing.T) {
				// run test for each key
				cache := newTestDaoCache(t)
				defer cache.Close()

				// func to let Marshaller know the type of the `tt.data`,
				// rather than use `var data any`
				createEmptyTypedData := func() any {
					p := reflect.ValueOf(tt.data).Elem()
					return reflect.New(p.Type()).Interface()
				}

				// Check if key exists before save
				t.Run("FindBeforeSave", func(t *testing.T) {
					var data any
					err := cache.FindCache(key, &data)
					assert.Error(t, err) // Key should not exist before save
					assert.Empty(t, data)
				})

				// save cache
				t.Run("Save", func(t *testing.T) {
					err := tt.saveFunc(cache)
					assert.NoError(t, err)
				})

				// Check if key exists after save
				t.Run("FindAfterSave", func(t *testing.T) {
					data := createEmptyTypedData()

					err := cache.FindCache(key, &data)
					if assert.NoError(t, err) {
						assert.EqualValues(t, tt.data, data) // data should equal after cache save
					}
				})

				// Check if key exists after delete
				t.Run("DeleteAfterSave", func(t *testing.T) {
					err := tt.delFunc(cache)
					assert.NoError(t, err)
				})

				t.Run("FindAfterDelete", func(t *testing.T) {
					var data any
					err := cache.FindCache(key, &data)
					assert.Error(t, err)
					assert.Empty(t, data)
				})
			})
		}
	}
}

func TestUserLookupCacheInvalidation(t *testing.T) {
	d, database := newTestDao(t)
	t.Cleanup(func() { sqlDB, _ := database.DB(); sqlDB.Close() })
	c := newTestDaoCache(t)
	t.Cleanup(c.Close)
	d.SetCache(c)
	const email = "cache-lifecycle@example.org"
	users := d.FindUsersByEmail(email)
	require.Empty(t, users)
	user, err := d.NewUser("Original", email, "")
	require.NoError(t, err)
	users = d.FindUsersByEmail(email)
	require.Len(t, users, 1)
	require.Equal(t, user.ID, d.FindUser(user.Name, email).ID)

	queries := 0
	require.NoError(t, database.Callback().Query().Before("gorm:query").Register("test:cached_user_lookup", func(*gorm.DB) { queries++ }))
	d.FindUsersByEmail(email)
	require.Zero(t, queries)
	require.NoError(t, database.Callback().Query().Remove("test:cached_user_lookup"))

	const newEmail = "changed-cache@example.org"
	users = d.FindUsersByEmail(newEmail)
	require.Empty(t, users)
	user.Name, user.Email = "Changed", newEmail
	require.NoError(t, d.UpdateUser(&user))
	require.True(t, d.FindUser("Original", email).IsEmpty())
	users = d.FindUsersByEmail(email)
	require.Empty(t, users)
	users = d.FindUsersByEmail(newEmail)
	require.Len(t, users, 1)
	require.Equal(t, "Changed", users[0].Name)
	require.NoError(t, d.DelUser(&user))
	users = d.FindUsersByEmail(newEmail)
	require.Empty(t, users)
}

func TestUpdateUserWithoutCache(t *testing.T) {
	d, database := newTestDao(t)
	t.Cleanup(func() { sqlDB, _ := database.DB(); sqlDB.Close() })
	d.SetCache(nil)
	user, err := d.NewUser("Reader", "update@example.org", "")
	require.NoError(t, err)
	queries := 0
	require.NoError(t, database.Callback().Query().Before("gorm:query").Register("test:update_user_reads", func(*gorm.DB) { queries++ }))
	user.Link = "https://example.org"
	require.NoError(t, d.UpdateUser(&user))
	require.Zero(t, queries)

	require.NoError(t, database.Unscoped().Delete(&user).Error)
	require.ErrorIs(t, d.UpdateUser(&user), gorm.ErrRecordNotFound)
}

func TestIdentityQueryUsesCurrentTransaction(t *testing.T) {
	d, database := newTestDao(t)
	t.Cleanup(func() { sqlDB, _ := database.DB(); sqlDB.Close() })
	c := newTestDaoCache(t)
	t.Cleanup(c.Close)
	d.SetCache(c)
	user, err := d.NewUser("Reader", "fresh-cache@example.org", "")
	require.NoError(t, err)
	d.FindUsersByEmail(user.Email)
	require.NoError(t, database.Model(&user).UpdateColumn("is_admin", true).Error)
	users, err := dao.QueryUsersByEmail(database, user.Email)
	require.NoError(t, err)
	require.Len(t, users, 1)
	require.True(t, users[0].IsAdmin)
	rollback := errors.New("rollback")
	require.ErrorIs(t, database.Transaction(func(tx *gorm.DB) error {
		require.NoError(t, tx.Model(&user).UpdateColumn("name", "Uncommitted").Error)
		users, err := dao.QueryUsersByEmail(tx, user.Email)
		require.NoError(t, err)
		require.Equal(t, "Uncommitted", users[0].Name)
		return rollback
	}), rollback)
	users = d.FindUsersByEmail(user.Email)
	require.Equal(t, "Reader", users[0].Name)
}

func TestFindUserRejectsLegacyMailboxCacheEntry(t *testing.T) {
	d, database := newTestDao(t)
	t.Cleanup(func() { sqlDB, _ := database.DB(); sqlDB.Close() })
	c := newTestDaoCache(t)
	t.Cleanup(c.Close)
	d.SetCache(c)
	first, err := d.NewUser("Reader", "cafe@example.org", "")
	require.NoError(t, err)
	second, err := d.NewUser("Reader", "café@example.org", "")
	require.NoError(t, err)
	key := fmt.Sprintf(dao.UserByNameEmailKey, strings.ToLower(second.Name), second.Email)
	require.NoError(t, c.StoreCache(&first, key))
	require.Equal(t, second.ID, d.FindUser(second.Name, second.Email).ID)
}
