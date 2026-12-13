package handler

import (
	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/config"
	"mycloud-tools-admin/internal/param"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/service"
)

// Action 是一次工具接口的处理逻辑：入参已统一收敛成 param.Values，
// 返回的 data 会被包进 {code, message, data} 信封。
type Action func(c *gin.Context, values param.Values) (any, error)

// API 汇集全部接口的依赖。
type API struct {
	Cfg *config.Config
	Svc *service.Services
}

// New 创建汇集全部接口依赖的 API 实例。
func New(cfg *config.Config, svc *service.Services) *API {
	return &API{Cfg: cfg, Svc: svc}
}

// Get 注册一个从 query string 取参的接口。
func (a *API) Get(action Action) gin.HandlerFunc {
	return a.wrap(func(c *gin.Context) (param.Values, error) {
		return param.FromQuery(c), nil
	}, action)
}

// Post 注册一个从 JSON body 取参的接口。
func (a *API) Post(action Action) gin.HandlerFunc {
	return a.wrap(param.FromJSON, action)
}

// Delete 注册一个从 query string / 路径参数取参的删除接口。
func (a *API) Delete(action Action) gin.HandlerFunc {
	return a.wrap(func(c *gin.Context) (param.Values, error) {
		return param.FromQuery(c), nil
	}, action)
}

// wrap 是 Get/Post 的统一处理模板：解析参数 → 执行 Action → 按统一信封写响应，
// 各接口因此不必重复错误处理逻辑。
func (a *API) wrap(parse func(*gin.Context) (param.Values, error), action Action) gin.HandlerFunc {
	return func(c *gin.Context) {
		values, err := parse(c)
		if err != nil {
			// 参数解析失败：由 resp.From 转成业务错误码（如缺参 40001），按统一信封返回
			resp.Fail(c, resp.From(err))
			return
		}
		data, err := action(c, values)
		if err != nil {
			// 业务失败：HTTP 状态码与错误码由错误本身决定，保证成功/失败响应结构一致
			resp.Fail(c, resp.From(err))
			return
		}
		// 成功：包成 {code: 0, message: "ok", data} 信封；data 的顶层 key 必须与前端 results 声明一致
		resp.OK(c, data)
	}
}
