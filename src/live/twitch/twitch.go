package twitch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/bililive-go/bililive-go/src/configs"
	"github.com/bililive-go/bililive-go/src/live"
	"github.com/bililive-go/bililive-go/src/live/internal"
	"github.com/bililive-go/bililive-go/src/pkg/utils"
)

const (
	domain = "www.twitch.tv"
	cnName = "twitch"

	gqlURL   = "https://gql.twitch.tv/gql"
	clientID = "kimne78kx3ncx6brgo4mv6wki5h1ko"

	gqlRequestTimeout   = 15 * time.Second
	streamProbeTimeout  = 12 * time.Second
	maxGQLResponseBytes = 1 << 20
	m3u8PlaylistPrefix  = "#EXTM3U"
	twitchUserAgent     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	channelInfoQuery    = `query($login: String!) { user(login: $login) { displayName stream { title } } }`
	playbackTokenQuery  = `query($channelName: String!) { streamPlaybackAccessToken(channelName: $channelName, params: {platform: "web", playerBackend: "mediaplayer", playerType: "embed"}) { value signature } }`
	officialStreamURL   = "https://usher.ttvnw.net/api/channel/hls/%s.m3u8"
)

func init() {
	live.Register(domain, new(builder))
}

type builder struct{}

func (b *builder) Build(rawURL *url.URL) (live.Live, error) {
	login, err := parseLoginPath(rawURL.Path)
	if err != nil {
		return nil, err
	}
	return &Live{
		BaseLive: internal.NewBaseLive(rawURL),
		login:    login,
	}, nil
}

type Live struct {
	internal.BaseLive
	login string
}

type gqlPayload struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

type gqlError struct {
	Message string `json:"message"`
}

type channelInfoResponse struct {
	Data struct {
		User *struct {
			DisplayName string `json:"displayName"`
			Stream      *struct {
				Title string `json:"title"`
			} `json:"stream"`
		} `json:"user"`
	} `json:"data"`
	Errors []gqlError `json:"errors"`
}

type channelInfo struct {
	hostName string
	roomName string
	isLive   bool
}

type playbackTokenResponse struct {
	Data struct {
		Token *struct {
			Value     string `json:"value"`
			Signature string `json:"signature"`
		} `json:"streamPlaybackAccessToken"`
	} `json:"data"`
	Errors []gqlError `json:"errors"`
}

type streamCandidate struct {
	name     string
	url      string
	official bool
}

func parseLoginPath(path string) (string, error) {
	path = strings.Trim(strings.TrimSpace(path), "/")
	if path == "" {
		return "", live.ErrRoomUrlIncorrect
	}
	login := strings.SplitN(path, "/", 2)[0]
	if login == "" || login == "." || login == ".." {
		return "", live.ErrRoomUrlIncorrect
	}
	return login, nil
}

func (l *Live) postGQL(query string, variables map[string]any) ([]byte, error) {
	payload, err := json.Marshal(gqlPayload{Query: query, Variables: variables})
	if err != nil {
		return nil, fmt.Errorf("构造 Twitch GQL 请求失败: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), gqlRequestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, gqlURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("构造 Twitch GQL 请求失败: %w", err)
	}
	req.Header.Set("Client-Id", clientID)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Origin", "https://www.twitch.tv")
	req.Header.Set("Referer", "https://www.twitch.tv/")
	req.Header.Set("User-Agent", twitchUserAgent)

	resp, err := l.RequestSession.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接 Twitch GQL 接口失败（请检查网络或信息获取代理）: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxGQLResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("读取 Twitch GQL 响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("请求 Twitch GQL 返回 HTTP %d", resp.StatusCode)
	}
	return body, nil
}

func firstGQLError(gqlErrors []gqlError) string {
	for _, gqlErr := range gqlErrors {
		if message := strings.TrimSpace(gqlErr.Message); message != "" {
			return message
		}
	}
	return ""
}

func parseChannelInfo(body []byte) (*channelInfo, error) {
	var response channelInfoResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("解析 Twitch 频道信息失败: %w", err)
	}
	if message := firstGQLError(response.Errors); message != "" {
		return nil, fmt.Errorf("解析 Twitch GQL 错误响应: %s", message)
	}
	if response.Data.User == nil {
		return nil, live.ErrRoomNotExist
	}

	info := &channelInfo{hostName: response.Data.User.DisplayName}
	if response.Data.User.Stream != nil {
		info.isLive = true
		info.roomName = response.Data.User.Stream.Title
	}
	return info, nil
}

func parsePlaybackToken(body []byte) (value, signature string, err error) {
	var response playbackTokenResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", "", fmt.Errorf("解析 Twitch 播放令牌失败: %w", err)
	}
	if message := firstGQLError(response.Errors); message != "" {
		return "", "", fmt.Errorf("解析 Twitch GQL 错误响应: %s", message)
	}
	if response.Data.Token == nil || response.Data.Token.Value == "" || response.Data.Token.Signature == "" {
		// 播放令牌为空是 Twitch 对已下播频道的明确响应。保留 ErrLiveOffline
		// 语义，录制器才能结束无效重试并触发 LiveEnd 回收录制器。
		return "", "", fmt.Errorf("%w: 频道当前未开播或未返回播放令牌", live.ErrLiveOffline)
	}
	return response.Data.Token.Value, response.Data.Token.Signature, nil
}

func (l *Live) fetchChannelInfo() (*channelInfo, error) {
	body, err := l.postGQL(channelInfoQuery, map[string]any{"login": l.login})
	if err != nil {
		return nil, err
	}
	return parseChannelInfo(body)
}

func (l *Live) GetInfo() (*live.Info, error) {
	channel, err := l.fetchChannelInfo()
	if err != nil {
		return nil, err
	}
	return &live.Info{
		Live:     l,
		HostName: channel.hostName,
		RoomName: channel.roomName,
		Status:   channel.isLive,
	}, nil
}

func buildStreamCandidates(login, adProxyTemplate string) []streamCandidate {
	escapedLogin := url.PathEscape(login)
	candidates := make([]streamCandidate, 0, 2)
	if adProxyTemplate = strings.TrimSpace(adProxyTemplate); adProxyTemplate != "" {
		candidates = append(candidates, streamCandidate{
			name: "Twitch 去广告代理",
			url:  strings.ReplaceAll(adProxyTemplate, "{{ .Login }}", escapedLogin),
		})
	}
	candidates = append(candidates, streamCandidate{
		name:     "Twitch 官方",
		url:      fmt.Sprintf(officialStreamURL, escapedLogin),
		official: true,
	})
	return candidates
}

func buildOfficialStreamURL(rawURL, signature, token string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	query := url.Values{}
	query.Set("allow_source", "true")
	query.Set("allow_audio_only", "true")
	query.Set("sig", signature)
	query.Set("token", token)
	query.Set("fast_bread", "true")
	parsedURL.RawQuery = query.Encode()
	return parsedURL.String(), nil
}

func describeStreamRequestError(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "请求超时"
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "请求超时"
	}
	return "网络请求失败"
}

func (l *Live) GetStreamUrls() ([]*url.URL, error) {
	body, err := l.postGQL(playbackTokenQuery, map[string]any{"channelName": l.login})
	if err != nil {
		return nil, err
	}
	token, signature, err := parsePlaybackToken(body)
	if err != nil {
		return nil, err
	}

	adProxyTemplate := ""
	if cfg := configs.GetCurrentConfig(); cfg != nil {
		adProxyTemplate = cfg.Feature.TwitchDisableAdsProxy
	}

	client := utils.CreateDownloadClient()
	client.Timeout = streamProbeTimeout
	failures := make([]string, 0, 2)

	for _, candidate := range buildStreamCandidates(l.login, adProxyTemplate) {
		requestURL := candidate.url
		if candidate.official {
			requestURL, err = buildOfficialStreamURL(candidate.url, signature, token)
			if err != nil {
				failures = append(failures, candidate.name+": 地址无效")
				continue
			}
		}

		req, err := http.NewRequest(http.MethodGet, requestURL, nil)
		if err != nil {
			failures = append(failures, candidate.name+": 地址无效")
			continue
		}
		req.Header.Set("User-Agent", twitchUserAgent)
		req.Header.Set("Accept", "application/vnd.apple.mpegurl, application/x-mpegURL, */*")

		resp, err := client.Do(req)
		if err != nil {
			failures = append(failures, candidate.name+": "+describeStreamRequestError(err))
			continue
		}
		prefix, readErr := io.ReadAll(io.LimitReader(resp.Body, int64(len(m3u8PlaylistPrefix))))
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			failures = append(failures, fmt.Sprintf("%s: HTTP %d", candidate.name, resp.StatusCode))
			continue
		}
		if readErr != nil {
			failures = append(failures, candidate.name+": 读取响应失败")
			continue
		}
		if !strings.HasPrefix(string(prefix), m3u8PlaylistPrefix) {
			failures = append(failures, candidate.name+": 返回内容不是 HLS 播放列表")
			continue
		}

		parsedURL, err := url.Parse(requestURL)
		if err != nil {
			failures = append(failures, candidate.name+": 地址无效")
			continue
		}
		return []*url.URL{parsedURL}, nil
	}

	return nil, fmt.Errorf("无法获取 Twitch 直播流地址（%s）", strings.Join(failures, "；"))
}

func (l *Live) GetPlatformCNName() string {
	return cnName
}
