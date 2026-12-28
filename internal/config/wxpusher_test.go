package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWxPusherConfiguration(t *testing.T) {
	const yaml = "admin_notify:\n  wxpusher:\n    spt: SPT_fixture\n"
	conf, err := NewFromYAML("artalk.yml", []byte(yaml))
	require.NoError(t, err)
	require.Equal(t, NotifyWxPusherConf{SPT: "SPT_fixture"}, conf.AdminNotify.WxPusher)

	t.Setenv("ATK_ADMIN_NOTIFY_WXPUSHER_ENABLED", "true")
	t.Setenv("ATK_ADMIN_NOTIFY_WXPUSHER_SPT", "SPT_override")
	conf, err = NewFromYAML("artalk.yml", []byte(yaml))
	require.NoError(t, err)
	require.Equal(t, NotifyWxPusherConf{Enabled: true, SPT: "SPT_override"}, conf.AdminNotify.WxPusher)
}
