package service

import (
	"regexp"
	"strconv"
	"strings"

	"mycloud-tools-admin/internal/resp"
)

// uaPatterns 与前端 network/lib.ts 的 parseUserAgent 判定顺序严格一致，
// 顺序有讲究：Edge/Opera 的 UA 里同时含 Chrome、Safari，必须先匹配。
var (
	uaEdge     = regexp.MustCompile(`Edg(?:e|A|iOS)?/([\d.]+)`)
	uaOpera    = regexp.MustCompile(`OPR/([\d.]+)`)
	uaFirefox  = regexp.MustCompile(`Firefox/([\d.]+)`)
	uaChrome   = regexp.MustCompile(`Chrome/([\d.]+)`)
	uaVersion  = regexp.MustCompile(`Version/([\d.]+).*Safari`)
	uaSafari   = regexp.MustCompile(`Safari/([\d.]+)`)
	uaIE       = regexp.MustCompile(`Trident/.*rv:([\d.]+)`)
	uaWebKit   = regexp.MustCompile(`AppleWebKit/([\d.]+)`)
	uaIOS      = regexp.MustCompile(`CPU (?:iPhone )?OS ([\d_]+)`)
	uaMacOS    = regexp.MustCompile(`Mac OS X ([\d_.]+)`)
	uaAndroid  = regexp.MustCompile(`Android ([\d.]+)`)
	uaBot      = regexp.MustCompile(`(?i)(bot|crawler|spider|crawling|slurp|curl|wget|python-requests|headless|lighthouse|monitor)`)
	uaMobile   = regexp.MustCompile(`Mobile|Android|iPhone|iPad`)
	uaChromeOK = regexp.MustCompile(`Chrome|Edg|OPR`)
	uaApple    = regexp.MustCompile(`iPhone|iPad|iPod`)
)

// ParseUserAgent 解析 UA 字符串，输出的 summary 键与前端 user-agent-parse 结果一一对应。
func (s *Services) ParseUserAgent(ua string) map[string]any {
	ua = strings.TrimSpace(ua)
	browser, version := detectBrowser(ua)
	engine := detectEngine(ua)
	osName := detectOS(ua)
	isBot := uaBot.MatchString(ua)

	device := "桌面设备"
	// 设备类型判定顺序：爬虫 > 平板 > 手机，均不命中则为桌面
	switch {
	case isBot:
		device = "爬虫 / 机器人"
	case strings.Contains(ua, "iPad") || strings.Contains(ua, "Tablet"):
		device = "平板"
	case uaMobile.MatchString(ua):
		device = "手机"
	}

	browserText := browser
	if version != "" {
		browserText = browser + " " + version
	}
	major := "-"
	if version != "" {
		major = strings.SplitN(version, ".", 2)[0]
	}
	webkit := "-"
	if match := uaWebKit.FindStringSubmatch(ua); match != nil {
		webkit = match[1]
	}

	summary := resp.NewKV()
	summary.Set("浏览器", browserText)
	summary.Set("渲染内核", engine)
	summary.Set("操作系统", osName)
	summary.Set("设备类型", device)
	if isBot {
		summary.Set("是否爬虫", "是")
	} else {
		summary.Set("是否爬虫", "否")
	}
	summary.Set("主版本号", major)
	if uaMobile.MatchString(ua) {
		summary.Set("移动端", "是")
	} else {
		summary.Set("移动端", "否")
	}
	summary.Set("WebKit版本", webkit)
	summary.Set("UA长度", strconv.Itoa(len(ua)))

	return map[string]any{"summary": summary, "raw": ua}
}

// detectBrowser 识别浏览器及版本，匹配顺序与前端一致（特征强的标识优先）。
func detectBrowser(ua string) (string, string) {
	if match := uaEdge.FindStringSubmatch(ua); match != nil {
		return "Microsoft Edge", match[1]
	}
	if match := uaOpera.FindStringSubmatch(ua); match != nil {
		return "Opera", match[1]
	}
	if match := uaFirefox.FindStringSubmatch(ua); match != nil {
		return "Firefox", match[1]
	}
	if match := uaChrome.FindStringSubmatch(ua); match != nil {
		return "Chrome", match[1]
	}
	// 真 Safari 的版本号在 Version/ 字段里；Chrome 系 UA 虽含 Safari 字样但没有 Version 与它的组合
	if uaVersion.MatchString(ua) {
		if match := uaVersion.FindStringSubmatch(ua); match != nil {
			return "Safari", match[1]
		}
	}
	if match := uaSafari.FindStringSubmatch(ua); match != nil {
		return "Safari", match[1]
	}
	if match := uaIE.FindStringSubmatch(ua); match != nil {
		return "Internet Explorer", match[1]
	}
	return "未知浏览器", ""
}

// detectEngine 识别渲染内核，按 Blink / WebKit / Gecko / Trident 顺序判定。
func detectEngine(ua string) string {
	switch {
	// 带 AppleWebKit 且含 Chrome/Edg/OPR 标识的是 Blink（Chrome 系从 WebKit 分叉的内核）
	case strings.Contains(ua, "AppleWebKit") && uaChromeOK.MatchString(ua):
		return "Blink"
	case strings.Contains(ua, "AppleWebKit"):
		return "WebKit"
	case strings.Contains(ua, "Gecko/"):
		return "Gecko"
	case strings.Contains(ua, "Trident"):
		return "Trident"
	default:
		return "未知内核"
	}
}

// detectOS 识别操作系统名称与版本号。
func detectOS(ua string) string {
	switch {
	// Windows 11 的 UA 仍上报 NT 10.0，与 Win10 无法区分，故合并展示
	case strings.Contains(ua, "Windows NT 10.0"):
		return "Windows 10 / 11"
	case strings.Contains(ua, "Windows NT 6.3"):
		return "Windows 8.1"
	case strings.Contains(ua, "Windows NT 6.1"):
		return "Windows 7"
	case strings.Contains(ua, "Windows"):
		return "Windows"
	case uaApple.MatchString(ua):
		if match := uaIOS.FindStringSubmatch(ua); match != nil {
			return "iOS " + strings.ReplaceAll(match[1], "_", ".")
		}
		return "iOS"
	case uaMacOS.MatchString(ua):
		match := uaMacOS.FindStringSubmatch(ua)
		return "macOS " + strings.ReplaceAll(match[1], "_", ".")
	case uaAndroid.MatchString(ua):
		match := uaAndroid.FindStringSubmatch(ua)
		return "Android " + match[1]
	case strings.Contains(ua, "CrOS"):
		return "Chrome OS"
	case strings.Contains(ua, "Linux"):
		return "Linux"
	default:
		return "未知系统"
	}
}
