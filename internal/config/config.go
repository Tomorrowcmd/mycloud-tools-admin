// Package config 集中管理全部运行期配置，所有配置项均可通过环境变量覆盖。
package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 汇集全部运行期配置，均通过环境变量覆盖，未设置时使用默认值。
type Config struct {
	// Addr 监听地址。前端 vite 代理固定指向 127.0.0.1:9020，改动需同步修改 vite.config.ts。
	Addr string
	// GinMode 取值 debug / release / test。
	GinMode string

	// PostgreSQL 连接配置：若显式提供 APP_DB_DSN 则优先使用，否则由下方分项拼接。
	DBDSN          string
	DBHost         string
	DBPort         int
	DBUser         string
	DBPassword     string
	DBName         string
	DBSSLMode      string
	DBMaxOpenConns int
	DBMaxIdleConns int

	// AllowOrigins CORS 允许的来源，"*" 表示放开。开发环境走 vite 代理属于同源，通常用不到。
	AllowOrigins []string
	// Timezone 输出时间使用的时区。
	Timezone *time.Location
	// UpstreamTimeout 调用第三方服务（归属地、汇率、RDAP、代理请求）的超时。
	UpstreamTimeout time.Duration
	// GeoTTL IP 归属地缓存有效期。
	GeoTTL time.Duration
	// RateTTL 汇率缓存有效期，过期后重新拉取，失败则继续使用旧值。
	RateTTL time.Duration
	// CurrencyAPI 实时汇率源，留空表示只用内置静态汇率。
	CurrencyAPI string
	// OuiFile IEEE OUI 完整库（oui.csv）路径，设置后启动时导入。
	OuiFile string
	// PortFile IANA service-name-port-numbers.csv 路径，设置后启动时导入。
	PortFile string
	// RecordUsage 是否记录工具调用统计。
	RecordUsage bool
	// AccessLog 是否逐条打印请求日志（方法、状态码、耗时、来源、路径）。
	AccessLog bool
	// AllowPrivateTargets 是否允许 ping / HTTPS 证书 / 请求头代理等接口访问内网与回环地址。
	// 默认关闭：这些接口会由服务端主动发起连接，放开后等于对外提供 SSRF 跳板。
	AllowPrivateTargets bool
	// AllowFakeIP 是否放行 198.18.0.0/15（Clash / Mihomo / sing-box 等代理的 Fake-IP 虚拟网段）。
	// 默认开启：本地/虚拟机在宿主机开启代理 TUN 模式时，公网域名会被解析到 198.18.x.x，
	// 放行该网段可避免 ping / HTTP Header / SSL 检查误判公网域名为内网地址。
	AllowFakeIP bool
}

// Load 读取环境变量组装配置（若工作目录存在 .env 则先加载未显式设置的键），未设置的项使用默认值。
func Load() *Config {
	loadDotEnv(".env")
	tz := envString("APP_TIMEZONE", "Asia/Shanghai")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		// 时区库不可用（如精简镜像缺少 tzdata）时兜底为固定东八区，保证时间输出一致。
		loc = time.FixedZone("CST", 8*3600)
	}

	return &Config{
		Addr:                envString("APP_ADDR", ":9020"),
		GinMode:             envString("APP_GIN_MODE", "release"),
		DBDSN:               envString("APP_DB_DSN", ""),
		DBHost:              envString("APP_DB_HOST", "127.0.0.1"),
		DBPort:              envInt("APP_DB_PORT", 5432),
		DBUser:              envString("APP_DB_USER", "postgres"),
		DBPassword:          envString("APP_DB_PASSWORD", "postgres"),
		DBName:              envString("APP_DB_NAME", "mycloud_tools"),
		DBSSLMode:           envString("APP_DB_SSLMODE", "disable"),
		DBMaxOpenConns:      envInt("APP_DB_MAX_OPEN_CONNS", 20),
		DBMaxIdleConns:      envInt("APP_DB_MAX_IDLE_CONNS", 5),
		AllowOrigins:        envList("APP_ALLOW_ORIGINS", "*"),
		Timezone:            loc,
		UpstreamTimeout:     envDuration("APP_UPSTREAM_TIMEOUT", 10*time.Second),
		GeoTTL:              envDuration("APP_GEO_TTL", 24*time.Hour),
		RateTTL:             envDuration("APP_RATE_TTL", time.Hour),
		CurrencyAPI:         envString("APP_CURRENCY_API", "https://open.er-api.com/v6/latest/CNY"),
		OuiFile:             envString("APP_OUI_FILE", ""),
		PortFile:            envString("APP_PORT_FILE", ""),
		RecordUsage:         envBool("APP_RECORD_USAGE", true),
		AccessLog:           envBool("APP_ACCESS_LOG", true),
		AllowPrivateTargets: envBool("APP_ALLOW_PRIVATE_TARGETS", false),
		AllowFakeIP:         envBool("APP_ALLOW_FAKE_IP", true),
	}
}

// loadDotEnv 读取可选的本地 .env 文件（仅填充当前进程尚未设置的环境变量）。
// 容器或命令行显式传入的环境变量优先级永远高于 .env；文件不存在时静默忽略。
func loadDotEnv(path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		trimmed = strings.TrimPrefix(trimmed, "export ")
		key, value, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			continue
		}
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}

// PostgresDSN 返回 pgx 可直接使用的 PostgreSQL 连接串。
func (c *Config) PostgresDSN() string {
	if strings.TrimSpace(c.DBDSN) != "" {
		return strings.TrimSpace(c.DBDSN)
	}
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.DBUser, c.DBPassword),
		Host:   net.JoinHostPort(c.DBHost, strconv.Itoa(c.DBPort)),
		Path:   "/" + c.DBName,
	}
	q := u.Query()
	q.Set("sslmode", c.DBSSLMode)
	if c.Timezone != nil && c.Timezone.String() != "" && c.Timezone.String() != "CST" {
		q.Set("TimeZone", c.Timezone.String())
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// SafeDBTarget 返回脱敏后的数据库连接标识（不含密码），供启动日志与 /health 接口展示。
func (c *Config) SafeDBTarget() string {
	if strings.TrimSpace(c.DBDSN) != "" {
		if parsed, err := url.Parse(strings.TrimSpace(c.DBDSN)); err == nil && parsed.Host != "" {
			return fmt.Sprintf("postgres://%s%s", parsed.Host, parsed.Path)
		}
		return "postgres://(custom-dsn)"
	}
	return fmt.Sprintf("postgres://%s:%d/%s", c.DBHost, c.DBPort, c.DBName)
}

// envString 读取字符串环境变量，为空时返回默认值。
func envString(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// envInt 读取整数环境变量，为空或解析失败时返回默认值。
func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return parsed
}

// envBool 读取布尔环境变量，为空或解析失败时返回默认值。
func envBool(key string, def bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return parsed
}

// envDuration 读取时长环境变量，兼容 Go duration 写法与纯秒数写法。
func envDuration(key string, def time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	if parsed, err := time.ParseDuration(v); err == nil {
		return parsed
	}
	// 兼容纯秒数写法，例如 APP_UPSTREAM_TIMEOUT=8
	if seconds, err := strconv.Atoi(v); err == nil {
		return time.Duration(seconds) * time.Second
	}
	return def
}

// envList 读取逗号分隔的列表环境变量，自动去除空白并丢弃空项。
func envList(key, def string) []string {
	v := envString(key, def)
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
