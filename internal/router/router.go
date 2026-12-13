// Package router 组装 gin 引擎：注册中间件与兜底路由，并把工具接口双挂载到 /api/v1 与 /v1。
package router

import (
	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/config"
	"mycloud-tools-admin/internal/handler"
	"mycloud-tools-admin/internal/middleware"
	"mycloud-tools-admin/internal/store"
)

// New 组装 gin 引擎。前端 axios 的 baseURL 为 /api，接口路径由文档定义为 /v1/...，
// 且 vite 代理不重写路径，因此对外真实路径是 /api/v1/...；同时把同一套路由再挂到
// /v1 下，方便直接用 curl 或第三方客户端访问，无需带 /api 前缀。
func New(cfg *config.Config, st *store.Store, api *handler.API) *gin.Engine {
	engine := gin.New()
	// 开启后，路径匹配但方法不匹配的请求走 NoMethod，能给出「不支持 xxx 方法」的提示。
	engine.HandleMethodNotAllowed = true
	// 中间件注册顺序即执行顺序：
	// Recovery 必须最先注册（最外层），才能兜住后续所有中间件与 handler 的 panic；
	// Access 在 Next 返回后才记录耗时，能覆盖完整处理链路；
	// CORS 在业务逻辑之前短路预检请求；
	// Usage 最后注册，Next 之后拿到最终响应码，据此决定是否计数。
	engine.Use(middleware.Recovery())
	engine.Use(middleware.Access(cfg.AccessLog))
	engine.Use(middleware.CORS(cfg.AllowOrigins))
	engine.Use(middleware.Usage(st, cfg.RecordUsage))

	// 未匹配的请求统一返回业务信封格式的 404/405，而不是 gin 默认的空响应。
	engine.NoRoute(handler.NotFound)
	engine.NoMethod(handler.MethodNotAllowed)

	register(engine.Group("/api/v1"), api)
	register(engine.Group("/v1"), api)

	return engine
}

// register 把全部工具接口挂到给定路由组。新增接口只需改这一处。
func register(group *gin.RouterGroup, api *handler.API) {
	// 连通性自检与使用统计
	group.GET("/health", api.Get(api.Health))
	group.GET("/stats", api.Get(api.UsageStats))

	// C 档：状态码与 MIME 全量检索
	group.GET("/codec/http-status-lookup", api.Get(api.HTTPStatusLookup))
	group.GET("/codec/mime-lookup", api.Get(api.MIMELookup))

	// C 档：服务器时间校时
	group.GET("/datetime/current-timestamp", api.Get(api.CurrentTimestamp))
	// B 档：节假日
	group.GET("/datetime/holiday-lookup", api.Get(api.HolidayLookup))

	// B 档：汇率与个税
	group.GET("/calc/currency-converter", api.Get(api.CurrencyConverter))
	group.POST("/calc/tax-calculator", api.Post(api.TaxCalculator))

	// B 档：RSA 密钥生成与现代密码哈希、ISO 镜像校验记录持久化
	group.POST("/crypto/rsa-keygen", api.Post(api.RSAKeygen))
	group.POST("/crypto/argon2-hash", api.Post(api.Argon2Hash))
	group.POST("/crypto/scrypt-hash", api.Post(api.ScryptHash))
	group.POST("/crypto/pbkdf2-password", api.Post(api.PBKDF2Password))
	group.GET("/crypto/iso-checksums", api.Get(api.ListISOChecksums))
	group.POST("/crypto/iso-checksums", api.Post(api.SaveISOChecksum))
	group.DELETE("/crypto/iso-checksums/:id", api.Delete(api.DeleteISOChecksum))

	// A 档：必须后端才能拿到的能力
	group.GET("/network/ssl-cert-check", api.Get(api.SSLCertCheck))
	group.POST("/network/ping-test", api.Post(api.PingTest))
	group.GET("/network/http-header-lookup", api.Get(api.HTTPHeaderLookup))
	group.GET("/network/mac-address-lookup", api.Get(api.MACAddressLookup))

	// B 档：网络类
	group.GET("/network/ip-lookup", api.Get(api.IPLookup))
	group.GET("/network/ipv6-lookup", api.Get(api.IPv6Lookup))
	group.GET("/network/dns-lookup", api.Get(api.DNSLookup))
	group.GET("/network/domain-resolve", api.Get(api.DomainResolve))
	group.GET("/network/whois-lookup", api.Get(api.WhoisLookup))
	group.GET("/network/port-lookup", api.Get(api.PortLookup))
	group.POST("/network/user-agent-parse", api.Post(api.UserAgentParse))
}
