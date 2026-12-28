package notify_pusher_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/artalkjs/artalk/v2/internal/config"
	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/internal/notify_pusher"
	"github.com/artalkjs/artalk/v2/test"
	"github.com/stretchr/testify/require"
)

type wxPusherTransport func(*http.Request) (*http.Response, error)

func (f wxPusherTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestWxPusherAdminAlerts(t *testing.T) {
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	var requests []string
	http.DefaultTransport = wxPusherTransport(func(r *http.Request) (*http.Response, error) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "https://wxpusher.zjiecode.com/api/send/message/simple-push", r.URL.String())
		require.Equal(t, "application/json", r.Header.Get("Content-Type"))
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		requests = append(requests, string(body))
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"code":1000,"data":[{"code":1000}]}`)),
		}, nil
	})

	app, err := test.NewTestApp()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })
	settings := config.AdminNotifyConf{
		Email:         &config.AdminEmailConf{},
		NotifySubject: "Private subject",
		WxPusher:      config.NotifyWxPusherConf{SPT: "SPT_fixture"},
	}
	comment := entity.Comment{Content: "Private comment", UserID: 1001, SiteName: "Site A", PageKey: "/test/1000.html"}
	require.NoError(t, app.Dao().CreateComment(&comment))
	push := func(parent *entity.Comment) {
		pusher := notify_pusher.NewNotifyPusher(&notify_pusher.NotifyPusherConf{Dao: app.Dao(), AdminNotifyConf: settings})
		pusher.Push(&comment, parent)
	}
	push(nil)
	require.Empty(t, requests)

	settings.WxPusher.Enabled = true
	comment.IsPending = true
	push(nil)
	require.Empty(t, requests)

	settings.NotifyPending = true
	push(nil)
	require.Len(t, requests, 1)
	require.JSONEq(t, `{"spt":"SPT_fixture","contentType":1,"content":"Artalk – Comment awaiting moderation"}`, requests[0])

	comment.IsPending = false
	push(nil)
	require.Len(t, requests, 2)
	require.JSONEq(t, `{"spt":"SPT_fixture","contentType":1,"content":"Artalk – New comment"}`, requests[1])

	parent := entity.Comment{UserID: 1002, Content: "Parent", SiteName: comment.SiteName, PageKey: comment.PageKey}
	require.NoError(t, app.Dao().CreateComment(&parent))
	comment.Rid, comment.RootID = parent.ID, parent.ID
	push(&parent)
	require.Len(t, requests, 2)
	settings.NoiseMode = true
	push(&parent)
	require.Len(t, requests, 3)
}
