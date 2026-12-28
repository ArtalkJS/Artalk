package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var wxPusherToken = regexp.MustCompile(`^SPT_[A-Za-z0-9_-]+$`)

type wxPusherStatus struct {
	Code    int   `json:"code"`
	Success *bool `json:"success"`
}

func (s wxPusherStatus) accepted() bool {
	return s.Code == 1000 && (s.Success == nil || *s.Success)
}

// SendWxPusher sends a status-only alert to the administrator's Simple Push Token.
func SendWxPusher(ctx context.Context, spt string, pending bool) error {
	spt = strings.TrimSpace(spt)
	if !wxPusherToken.MatchString(spt) {
		return errors.New("invalid Simple Push Token")
	}

	content := "Artalk – New comment"
	if pending {
		content = "Artalk – Comment awaiting moderation"
	}
	body, err := json.Marshal(map[string]any{"spt": spt, "contentType": 1, "content": content})
	if err != nil {
		return errors.New("cannot encode notification")
	}
	const endpoint = "https://wxpusher.zjiecode.com/api/send/message/simple-push"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return errors.New("cannot create notification request")
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{
		Timeout: 5 * time.Second,
		// A redirect could forward the SPT to another host.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("notification request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}

	// An accepted request can still contain a failed recipient.
	var result struct {
		wxPusherStatus
		Data []wxPusherStatus `json:"data"`
	}
	const limit = 16 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit || json.Unmarshal(data, &result) != nil {
		return errors.New("invalid notification response")
	}
	if !result.accepted() || len(result.Data) != 1 || !result.Data[0].accepted() {
		return errors.New("notification rejected")
	}
	return nil
}
