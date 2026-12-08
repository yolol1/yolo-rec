package proxy

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bililive-go/bililive-go/src/configs"
)

func TestProxyURLPrecedence(t *testing.T) {
	previous := configs.GetCurrentConfig()
	t.Cleanup(func() {
		configs.SetCurrentConfig(previous)
	})
	t.Setenv("ALL_PROXY", "")
	t.Setenv("all_proxy", "")
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("https_proxy", "")
	t.Setenv("HTTP_PROXY", "")
	t.Setenv("http_proxy", "")

	cfg := configs.NewConfig()
	cfg.Proxy = configs.Proxy{
		Enable: true,
		URL:    "http://127.0.0.1:7890",
		InfoProxy: &configs.ProxyEntry{
			Enable: true,
			URL:    "socks5://127.0.0.1:1080",
		},
		DownloadProxy: &configs.ProxyEntry{
			Enable: false,
			URL:    "http://127.0.0.1:8081",
		},
	}
	configs.SetCurrentConfig(cfg)

	assert.Equal(t, "http://127.0.0.1:7890", GetProxyURL())
	assert.Equal(t, "socks5://127.0.0.1:1080", GetInfoProxyURL())
	assert.Equal(t, "http://127.0.0.1:7890", GetDownloadProxyURL())
}
