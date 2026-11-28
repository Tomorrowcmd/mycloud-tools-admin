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

func (a *API) wrap(parse func(*gin.Context) (param.Values, error), action Action) gin.HandlerFunc {
	return func(c *gin.Context) {
		values, err := parse(c)
		if err != nil {
			resp.Fail(c, resp.From(err))
			return
		}
		data, err := action(c, values)
		if err != nil {
			resp.Fail(c, resp.From(err))
			return
		}
		resp.OK(c, data)
	}
}
