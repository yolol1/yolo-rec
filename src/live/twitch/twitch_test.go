package twitch

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/bililive-go/bililive-go/src/live"
)

func TestParseLoginPath(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		want    string
		wantErr error
	}{
		{name: "普通频道", path: "/irissiri129", want: "irissiri129"},
		{name: "带尾斜杠", path: "/irissiri129/", want: "irissiri129"},
		{name: "带子路径", path: "/irissiri129/videos", want: "irissiri129"},
		{name: "空路径", path: "/", wantErr: live.ErrRoomUrlIncorrect},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseLoginPath(tt.path)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("parseLoginPath() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("parseLoginPath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseChannelInfo(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantHost   string
		wantRoom   string
		wantLive   bool
		wantErr    error
		errContain string
	}{
		{
			name:     "直播中",
			body:     `{"data":{"user":{"displayName":"艾怡","stream":{"title":"测试直播"}}}}`,
			wantHost: "艾怡",
			wantRoom: "测试直播",
			wantLive: true,
		},
		{
			name:     "未开播",
			body:     `{"data":{"user":{"displayName":"艾怡","stream":null}}}`,
			wantHost: "艾怡",
		},
		{
			name:    "频道不存在",
			body:    `{"data":{"user":null}}`,
			wantErr: live.ErrRoomNotExist,
		},
		{
			name:       "GQL 错误",
			body:       `{"errors":[{"message":"service unavailable"}]}`,
			errContain: "service unavailable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseChannelInfo([]byte(tt.body))
			if tt.wantErr != nil || tt.errContain != "" {
				if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
					t.Fatalf("parseChannelInfo() error = %v, want %v", err, tt.wantErr)
				}
				if tt.errContain != "" && (err == nil || !strings.Contains(err.Error(), tt.errContain)) {
					t.Fatalf("parseChannelInfo() error = %v, want contains %q", err, tt.errContain)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseChannelInfo() unexpected error: %v", err)
			}
			if got.hostName != tt.wantHost || got.roomName != tt.wantRoom || got.isLive != tt.wantLive {
				t.Fatalf("parseChannelInfo() = %+v, want host=%q room=%q live=%v", got, tt.wantHost, tt.wantRoom, tt.wantLive)
			}
		})
	}
}

func TestParsePlaybackToken(t *testing.T) {
	value, signature, err := parsePlaybackToken([]byte(`{"data":{"streamPlaybackAccessToken":{"value":"token","signature":"signature"}}}`))
	if err != nil {
		t.Fatalf("parsePlaybackToken() unexpected error: %v", err)
	}
	if value != "token" || signature != "signature" {
		t.Fatalf("parsePlaybackToken() = %q, %q", value, signature)
	}

	_, _, err = parsePlaybackToken([]byte(`{"data":{"streamPlaybackAccessToken":null}}`))
	if err == nil {
		t.Fatal("parsePlaybackToken() expected error for missing token")
	}
	if !errors.Is(err, live.ErrLiveOffline) {
		t.Fatalf("parsePlaybackToken() error = %v, want %v", err, live.ErrLiveOffline)
	}
}

func TestBuildStreamCandidates(t *testing.T) {
	candidates := buildStreamCandidates("irissiri129", "")
	if len(candidates) != 1 {
		t.Fatalf("默认应只包含官方地址，实际得到 %d 个候选", len(candidates))
	}
	if !candidates[0].official || !strings.Contains(candidates[0].url, "/irissiri129.m3u8") {
		t.Fatalf("默认候选不正确: %+v", candidates[0])
	}

	candidates = buildStreamCandidates("irissiri129", "https://example.com/{{ .Login }}.m3u8")
	if len(candidates) != 2 {
		t.Fatalf("配置去广告代理后应包含两个候选，实际得到 %d 个", len(candidates))
	}
	if candidates[0].url != "https://example.com/irissiri129.m3u8" {
		t.Fatalf("去广告代理地址不正确: %s", candidates[0].url)
	}
	if !candidates[1].official {
		t.Fatal("官方地址应始终作为兜底候选")
	}
}

func TestBuildOfficialStreamURL(t *testing.T) {
	rawURL, err := buildOfficialStreamURL("https://usher.ttvnw.net/api/channel/hls/test.m3u8", "签名", "令牌")
	if err != nil {
		t.Fatalf("buildOfficialStreamURL() unexpected error: %v", err)
	}
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("解析结果失败: %v", err)
	}
	query := parsedURL.Query()
	if query.Get("sig") != "签名" || query.Get("token") != "令牌" {
		t.Fatalf("官方地址查询参数不正确: %s", parsedURL.RawQuery)
	}
}

func TestBuilderRejectsMissingChannel(t *testing.T) {
	rawURL, err := url.Parse("https://www.twitch.tv/")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := new(builder).Build(rawURL); !errors.Is(err, live.ErrRoomUrlIncorrect) {
		t.Fatalf("Build() error = %v, want %v", err, live.ErrRoomUrlIncorrect)
	}
}

func TestTwitchIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION_TESTS") != "1" {
		t.Skip("需要访问 Twitch 线上接口；设置 RUN_INTEGRATION_TESTS=1 后运行")
	}

	login := os.Getenv("TWITCH_TEST_CHANNEL")
	if login == "" {
		login = "irissiri129"
	}
	rawURL, err := url.Parse(fmt.Sprintf("https://www.twitch.tv/%s", login))
	if err != nil {
		t.Fatal(err)
	}
	builtLive, err := new(builder).Build(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	twitchLive := builtLive.(*Live)

	info, err := twitchLive.GetInfo()
	if err != nil {
		t.Fatal(err)
	}
	if info.HostName == "" {
		t.Fatal("成功获取信息但主播名称为空")
	}
	t.Logf("主播名称: %s, 房间标题: %s, 直播状态: %v", info.HostName, info.RoomName, info.Status)

	if !info.Status {
		t.Log("频道当前未开播，跳过直播流地址检查")
		return
	}
	urls, err := twitchLive.GetStreamUrls()
	if err != nil {
		t.Fatal(err)
	}
	if len(urls) == 0 {
		t.Fatal("直播中但未获取到播放地址")
	}
	for _, streamURL := range urls {
		t.Logf("播放地址: %s", streamURL.String())
	}
}
