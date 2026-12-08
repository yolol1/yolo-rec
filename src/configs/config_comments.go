package configs

import "gopkg.in/yaml.v3"

// DecorateConfigNode 将硬编码的中文注释注入到配置节点树中。
func DecorateConfigNode(node *yaml.Node) {
	if node.Kind != yaml.DocumentNode || len(node.Content) == 0 {
		return
	}
	root := node.Content[0]
	if root.Kind != yaml.MappingNode {
		return
	}

	root.HeadComment = `# 这个配置文件内的注释是自动生成的，请不要手动修改。
# 需要修改注释时，请在 src/configs/config_comments.go 文件内修改。`

	setFieldLineComment(root, "ffmpeg_path", "# 如果此项为空，就自动在环境变量里寻找")

	setFieldComment(root, "out_put_tmpl",
		`# '{{ .Live.GetPlatformCNName }}/{{ .HostName | filenameFilter }}/[{{ now | date "2006-01-02 15-04-05"}}][{{ .HostName | filenameFilter }}][{{ .RoomName | filenameFilter }}].flv'
# ./平台名称/主播名字/[时间戳][主播名字][房间名字].flv
# https://github.com/bililive-go/bililive-go/wiki/More-Tips`, "")

	splitNode := findNode(root, "video_split_strategies")
	if splitNode != nil {
		setFieldComment(splitNode, "max_file_size",
			`# 仅在使用 ffmpeg 或 bililive-recorder 下载器时生效
# 支持可读格式，如: 500MB, 1GB, 1.5GB, 1024KB
# 也支持纯数字（视为字节），如: 1073741824
# 有效值为正数，默认值 0 为不限制
# 负数为非法值，程序会输出 log 提醒，并无视所设定的数值`, "")
	}

	finishNode := findNode(root, "on_record_finished")
	if finishNode != nil {
		setFieldComment(finishNode, "custom_commandline",
			`#  当 custom_commandline 的值 不为空时，convert_to_mp4 的值会被无视，
#  而是在录制结束后直接执行 custom_commandline 中的命令。
#  在 custom_commandline 执行结束后，程序还会继续查看 delete_flv_after_convert 的值，
#  来判断是否需要删除原始 flv 文件。
#  以下是一个在录制结束后将 flv 视频转换为同名 mp4 视频的示例：
#  custom_commandline: '{{ .Ffmpeg }} -hide_banner -i "{{ .FileName }}" -c copy "{{ .FileName | trimSuffix (.FileName | ext)}}.mp4"'`, "")

		setFieldComment(finishNode, "burn_subtitles",
			`# 是否将 ASS 弹幕字幕硬编码（烧录）到视频中
# 开启后会使用 FFmpeg 重编码视频，将字幕叠加到画面上
# 需要同时开启弹幕录制（danmaku_enable）才有 ASS 文件可烧录`, "")

		setFieldComment(finishNode, "burn_subtitles_codec",
			`# 烧录字幕时使用的视频编码器
# 默认 libx264（H.264），兼容性最好
# 可选 libx265（H.265，压缩率更高但编码更慢）`, "")

		setFieldComment(finishNode, "burn_subtitles_crf",
			`# 烧录字幕时的 CRF（恒定速率因子）质量值
# 范围 0-51，数值越小画质越好，文件越大
# 默认 18（视觉无损），推荐范围 15-23`, "")

		setFieldComment(finishNode, "burn_subtitles_preset",
			`# 烧录字幕时的编码预设
# 影响编码速度和压缩率的平衡
# 可选: ultrafast, superfast, veryfast, faster, fast, medium, slow, slower, veryslow
# 默认 medium，越慢画质越好但耗时越长`, "")

		setFieldComment(finishNode, "burn_delete_ass",
			`# 烧录完成后是否删除原始 ASS 字幕文件
# 默认 false（保留 ASS 文件）`, "")

		setFieldComment(finishNode, "burn_delete_source",
			`# 烧录完成后是否删除源视频文件（如 MP4/FLV）
# 默认 false（保留源文件，同时存在源文件和烧录后的 MKV）
# 开启后仅保留烧录完成的 MKV 文件`, "")

		biliPublishNode := findNode(finishNode, "bili_publish")
		if biliPublishNode != nil {
			biliPublishNode.HeadComment = `# B站投稿配置
# 启用后录制完成的视频会自动投稿到 B站
# 注意：还需在直播间列表中单独开启指定房间的"投稿B站"开关才会实际投稿`
			setFieldComment(biliPublishNode, "enable", "# 是否启用B站投稿（总开关，仍需房间级开关配合）", "")
			setFieldComment(biliPublishNode, "title_tmpl", "# 投稿标题模板，支持 {{ .HostName }}、{{ .RoomName }}、{{ .FileTime }}（录制文件时间）、{{ now }} 等变量", "")
			setFieldComment(biliPublishNode, "p_title_tmpl", "# 分P标题模板（多文件投稿时每个分P的标题），支持 {{ .FileTime }}、{{ .Index }}、{{ .FileName }}，留空使用主标题", "")
			setFieldComment(biliPublishNode, "desc_tmpl", "# 投稿简介模板，支持同上变量", "")
			setFieldComment(biliPublishNode, "tid", "# B站分区 tid（21 = 直播，其他分区请自行查询）", "")
			setFieldComment(biliPublishNode, "tags", "# 投稿标签，最多 12 个", "")
			setFieldComment(biliPublishNode, "cover_use_extracted", "# 优先使用 extract_cover 阶段生成的封面（需同时开启 save_cover）", "")
			setFieldComment(biliPublishNode, "dtime", "# 定时发布（RFC3339 格式，如 2026-08-20T20:00:00+08:00），留空立即发布", "")
			setFieldComment(biliPublishNode, "delete_after", "# 投稿成功后是否删除本地文件，默认 false", "")
			setFieldComment(biliPublishNode, "season_tmpl", "# 合集标题模板：同一主播的录像会自动加入同名合集（不存在则自动创建），留空表示不加入合集", "")
			setFieldComment(biliPublishNode, "no_dynamic", "# 投稿后不产生投稿动态，默认 true", "")
			setFieldComment(biliPublishNode, "cookie", "# 显式指定投稿 Cookie（留空则复用全局 Cookies 中的 B站登录态）", "")
		}
	}

	setFieldHeadComment(root, "notify", "# 通知服务配置")
	notifyNode := findNode(root, "notify")
	if notifyNode != nil {
		setFieldComment(notifyNode, "send_recording_summary",
			`# 录制结束后是否推送录制文件摘要（文件数量、文件名、大小）
# 需要至少开启一个通知渠道（Telegram/Email/Bark）才会生效`, "")
		telegram := findNode(notifyNode, "telegram")
		if telegram != nil {
			setFieldComment(telegram, "enable", "# 是否开启Telegram通知", "")
			setFieldComment(telegram, "withNotification", "# 是否启用声音通知", "")
			setFieldComment(telegram, "botToken", "# Telegram机器人Token", "")
			setFieldComment(telegram, "chatID", "# Telegram聊天ID", "")
		}
		email := findNode(notifyNode, "email")
		if email != nil {
			setFieldComment(email, "enable", "# 是否开启Email通知", "")
			setFieldComment(email, "smtpHost", "# SMTP服务器地址 (例如: smtp.gmail.com, smtp.qq.com等)", "")
			setFieldComment(email, "smtpPort", "# SMTP服务器端口 (常用端口: 25, 465, 587)", "")
			setFieldComment(email, "senderEmail", "# 发送者邮箱地址", "")
			setFieldComment(email, "senderPassword", "# 发送者邮箱授权码或应用专用密码", "")
			setFieldComment(email, "recipientEmail", "# 接收者邮箱地址 ", "")
		}
		barkNode := findNode(notifyNode, "bark")
		if barkNode != nil {
			setFieldComment(barkNode, "enable", "# 是否开启Bark通知(iOS)", "")
			setFieldComment(barkNode, "serverURL", "# Bark服务器地址，默认 https://api.day.app，支持自建", "")
			setFieldComment(barkNode, "deviceKey", "# 设备推送密钥（在Bark App首页获取）", "")
			setFieldComment(barkNode, "sound", "# 推送铃声（可选，如 alarm、birdsong、glass 等）", "")
			setFieldComment(barkNode, "group", "# 通知分组名称（可选）", "")
			setFieldComment(barkNode, "icon", "# 自定义图标URL（可选）", "")
			setFieldComment(barkNode, "level", "# 通知级别（可选）: active/timeSensitive/passive/critical", "")
		}
	}

	// 特殊处理 live_rooms
	// 注释需要出现在 live_rooms 列表的第一个元素上方
	liveRoomsNode := findNode(root, "live_rooms")
	if liveRoomsNode != nil && liveRoomsNode.Kind == yaml.SequenceNode && len(liveRoomsNode.Content) > 0 {
		firstItem := liveRoomsNode.Content[0]
		firstItem.HeadComment = `# quality参数目前仅B站启用，默认为0
# (B站)0代表原画PRO(HEVC)优先, 其他数值为原画(AVC)
# 原画PRO会保存为.ts文件, 原画为.flv
# HEVC相比AVC体积更小, 减少35%体积, 画质相当, 但是B站转码有时候会崩`
	}

	// Proxy 代理配置注释
	setFieldHeadComment(root, "proxy", "# 代理配置（支持 HTTP 和 SOCKS5 代理）")
	proxyNode := findNode(root, "proxy")
	if proxyNode != nil {
		setFieldComment(proxyNode, "enable",
			`# 通用代理开关
# false: 使用系统环境变量 (HTTP_PROXY, HTTPS_PROXY, ALL_PROXY)
# true: 使用下方配置的代理地址`, "")
		setFieldComment(proxyNode, "url",
			`# 通用代理地址，支持以下格式：
# HTTP 代理: http://host:port 或 http://user:pass@host:port
# SOCKS5 代理: socks5://host:port 或 socks5://user:pass@host:port
# 示例: socks5://127.0.0.1:1080 (翻墙软件常用端口)
# 此地址同时用于信息获取和下载，除非下方单独配置了专用代理`, "")
		setFieldComment(proxyNode, "info_proxy",
			`# 信息获取专用代理（可选，覆盖通用代理设置）
# 仅用于获取直播间信息、平台 API 请求等
# 注意：通过 bililive-tools 间接获取信息的平台（如抖音）暂不受此代理设置影响
# 如果只想为信息获取使用代理（例如解决临时 IP 封禁），可以只配置此项`, "")
		setFieldComment(proxyNode, "download_proxy",
			`# 下载专用代理（可选，覆盖通用代理设置）
# 仅用于下载直播流数据
# 如果不想让下载流量走代理，可以将此项的 enable 设为 false`, "")
	}

	// Feature 功能配置注释
	featureNode := findNode(root, "feature")
	if featureNode != nil {
		setFieldComment(featureNode, "downloader_type",
			`# 下载器类型：ffmpeg（默认）、native（内置 FLV 解析器）、bililive-recorder
# ffmpeg: 使用 FFmpeg 录制，支持所有流格式，需要安装 FFmpeg
# native: 使用内置 FLV 解析器，仅支持 FLV 流，无需额外依赖
# bililive-recorder: 使用 BililiveRecorder CLI，仅支持 FLV 流`, "")
		setFieldComment(featureNode, "enable_flv_proxy_segment",
			`# FLV 代理分段功能（仅对 FFmpeg 下载器生效）
# 当检测到视频编码参数变化（新的 SPS/PPS）时，会主动断开连接触发 FFmpeg 分段
# 这可以避免因编码参数变化导致的花屏问题
# 注意：启用后会在本地启动一个 FLV 代理服务器，FFmpeg 从代理读取流`, "")
		setFieldComment(featureNode, "save_as_ts",
			`# 是否自动将录制视频保存/转封装为 TS 格式（推荐开启，解决 FLV 拖动进度条卡顿问题）
# 默认启用，如需关闭请设置为 false
# TS 录制结束后会自动执行无损时间戳修复，避免进度条为 0 或音频轨道无法识别`, "")
		setFieldComment(featureNode, "twitch_disable_ads_proxy",
			`# Twitch 的去广告 M3U8 代理地址
# 为空时仅使用 Twitch 官方流地址；如需去广告可自行配置，如: https://example.com/{{ .Login }}.m3u8
# 社区去广告节点可能随时失效，配置前请先确认可用性`, "")
	}
}

func findNode(mapNode *yaml.Node, key string) *yaml.Node {
	for i := 0; i < len(mapNode.Content); i += 2 {
		if mapNode.Content[i].Value == key {
			return mapNode.Content[i+1]
		}
	}
	return nil
}

func setFieldComment(mapNode *yaml.Node, key, headComment, lineComment string) {
	for i := 0; i < len(mapNode.Content); i += 2 {
		k := mapNode.Content[i]
		if k.Value == key {
			if headComment != "" {
				k.HeadComment = headComment
			}
			if lineComment != "" {
				k.LineComment = lineComment
			}
			return
		}
	}
}

func setFieldLineComment(mapNode *yaml.Node, key, lineComment string) {
	for i := 0; i < len(mapNode.Content); i += 2 {
		k := mapNode.Content[i]
		if k.Value == key {
			k.LineComment = lineComment
			return
		}
	}
}

func setFieldHeadComment(mapNode *yaml.Node, key, headComment string) {
	for i := 0; i < len(mapNode.Content); i += 2 {
		k := mapNode.Content[i]
		if k.Value == key {
			k.HeadComment = headComment
			return
		}
	}
}
