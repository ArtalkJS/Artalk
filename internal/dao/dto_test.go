package dao_test

import (
	"testing"

	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/test"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestBuildAdminUserDTOs(t *testing.T) {
	app, _ := test.NewTestApp()
	defer app.Cleanup()

	var users []entity.User
	require.NoError(t, app.Dao().DB().Order("id").Find(&users).Error)
	require.Greater(t, len(users), 1)

	queries := 0
	count := func(*gorm.DB) { queries++ }
	callbacks := app.Dao().DB().Callback()
	require.NoError(t, callbacks.Query().After("gorm:query").Register("test:count_queries", count))
	require.NoError(t, callbacks.Row().After("gorm:row").Register("test:count_queries", count))

	var expected []entity.AdminUserDTO
	var total int64
	for i := range users {
		dto := app.Dao().BuildAdminUserDTO(&users[i])
		expected = append(expected, dto)
		total += dto.CommentCount
	}
	require.Positive(t, total)
	require.Equal(t, len(users), queries)

	queries = 0
	require.Equal(t, expected, app.Dao().BuildAdminUserDTOs(users))
	require.Equal(t, 1, queries, "comment counts should be loaded in one query")

	require.Nil(t, app.Dao().BuildAdminUserDTOs(nil))
	require.Equal(t, 1, queries)
}
