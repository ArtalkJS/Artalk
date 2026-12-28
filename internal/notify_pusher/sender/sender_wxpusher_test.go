package sender

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type wxPusherTransport func(*http.Request) (*http.Response, error)

func (f wxPusherTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestWxPusherResponse(t *testing.T) {
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })

	const success = `{"code":1000,"success":true,"data":[{"code":1000}]}`
	for _, tc := range []struct {
		name     string
		status   int
		body     string
		accepted bool
	}{
		{"accepted", 200, success, true},
		{"redirect", 307, success, false},
		{"http error", 503, success, false},
		{"request rejected", 200, `{"code":1001,"msg":"private","data":[{"code":1000}]}`, false},
		{"unsuccessful", 200, `{"code":1000,"success":false,"data":[{"code":1000}]}`, false},
		{"missing recipient", 200, `{"code":1000,"data":[]}`, false},
		{"extra recipient", 200, `{"code":1000,"data":[{"code":1000},{"code":1000}]}`, false},
		{"recipient rejected", 200, `{"code":1000,"data":[{"code":1001}]}`, false},
		{"recipient failed", 200, `{"code":1000,"data":[{"code":1000,"success":false}]}`, false},
		{"malformed", 200, success + "private", false},
		{"oversized", 200, success + strings.Repeat(" ", 16<<10), false},
		{"transport error", 0, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			http.DefaultTransport = wxPusherTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				_, bounded := r.Context().Deadline()
				require.True(t, bounded)
				if tc.status == 0 {
					return nil, errors.New("private")
				}
				return &http.Response{
					StatusCode: tc.status,
					Header:     http.Header{"Location": {"https://redirect.invalid/"}},
					Body:       io.NopCloser(strings.NewReader(tc.body)),
				}, nil
			})
			err := SendWxPusher(t.Context(), "SPT_fixture", false)
			require.Equal(t, 1, calls)
			if tc.accepted {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				require.NotContains(t, err.Error(), "SPT_fixture")
				require.NotContains(t, err.Error(), "private")
			}
		})
	}
}

func TestWxPusherInvalidToken(t *testing.T) {
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	http.DefaultTransport = wxPusherTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("unexpected request")
		return nil, nil
	})
	for _, token := range []string{"", "SPT_", "AT_fixture", "SPT_bad token"} {
		require.Error(t, SendWxPusher(t.Context(), token, false))
	}
}
