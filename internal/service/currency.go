package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"mycloud-tools-admin/internal/num"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)

// rateResponse 对应 open.er-api.com 的返回结构，base 固定为 CNY。
type rateResponse struct {
	Result       string             `json:"result"`
	BaseCode     string             `json:"base_code"`
	Rates        map[string]float64 `json:"rates"`
	TimeLastUnix int64              `json:"time_last_update_unix"`
	ErrorType    string             `json:"error-type"`
}

// ConvertCurrency 以人民币为中间价换算，实时汇率不可用时退回内置静态参考汇率。
func (s *Services) ConvertCurrency(ctx context.Context, amount float64, from, to string) (map[string]any, error) {
	from = strings.ToUpper(strings.TrimSpace(from))
	to = strings.ToUpper(strings.TrimSpace(to))
	if from == "" {
		from = "USD"
	}
	if to == "" {
		to = "CNY"
	}

	currencies, err := s.Store.Currencies()
	if err != nil {
		return nil, resp.Internal(err)
	}
	if len(currencies) == 0 {
		return nil, resp.Internal(fmt.Errorf("币种基础数据为空"))
	}

	table := make(map[string]store.Currency, len(currencies))
	for _, item := range currencies {
		table[item.Code] = item
	}
	if _, ok := table[from]; !ok {
		return nil, resp.BadParam("不支持的币种：%s", from)
	}
	if _, ok := table[to]; !ok {
		return nil, resp.BadParam("不支持的币种：%s", to)
	}

	// cnyOf[code] = 1 单位该币种折合多少人民币
	// 初始值取 currency 表的内置静态汇率，实时源不可用时直接用它兜底
	cnyOf := make(map[string]float64, len(currencies))
	for _, item := range currencies {
		cnyOf[item.Code] = item.CNY
	}

	// 兜底顺序：实时汇率 → SQLite 缓存（见 loadRates）→ currency 表内置静态汇率
	scope := "内置静态参考汇率（非实时）"
	source := "本地 SQLite currency 表"
	updatedAt := "-"
	if live, liveSource, fetchedAt, liveErr := s.loadRates(ctx); liveErr == nil {
		applied := 0
		for code, perCNY := range live {
			if _, known := table[code]; !known || perCNY <= 0 {
				continue
			}
			// 上游口径是「1 元 = perCNY 外币」，取倒数换算成「1 外币 = ? 元」
			cnyOf[code] = 1 / perCNY
			applied++
		}
		// 至少覆盖一个币种才算实时成功，否则维持静态兜底口径
		if applied > 0 {
			scope = fmt.Sprintf("实时汇率（覆盖 %d/%d 个币种）", applied, len(table))
			source = liveSource
			updatedAt = fetchedAt.In(s.Cfg.Timezone).Format("2006-01-02 15:04:05")
		}
	} else {
		scope = fmt.Sprintf("内置静态参考汇率（实时源不可用：%s）", liveErr.Error())
	}

	fromRate := cnyOf[from]
	toRate := cnyOf[to]
	if fromRate <= 0 || toRate <= 0 {
		return nil, resp.Internal(fmt.Errorf("币种 %s/%s 的参考汇率缺失", from, to))
	}

	cny := amount * fromRate
	converted := cny / toRate
	rate := fromRate / toRate

	info := resp.NewKV()
	info.Set("源币种", fmt.Sprintf("%s %s", from, table[from].Name))
	info.Set("目标币种", fmt.Sprintf("%s %s", to, table[to].Name))
	info.Set("汇率", fmt.Sprintf("1 %s = %s %s", from, num.TrimFloat(num.Round(rate, 6)), to))
	if rate != 0 {
		info.Set("反向汇率", fmt.Sprintf("1 %s = %s %s", to, num.TrimFloat(num.Round(1/rate, 6)), from))
	} else {
		info.Set("反向汇率", "-")
	}
	info.Set("折人民币", num.Format(cny, 2)+" 元")
	info.Set("汇率口径", scope)
	info.Set("数据源", source)
	info.Set("更新时间", updatedAt)
	info.Set("缓存有效期", s.Cfg.RateTTL.String())

	rows := make([]map[string]any, 0, len(currencies))
	for _, item := range currencies {
		perUnit := cnyOf[item.Code]
		text := "-"
		if perUnit > 0 {
			text = num.Format(cny/perUnit, 2)
		}
		rows = append(rows, map[string]any{
			"code":   item.Code,
			"name":   item.Name,
			"symbol": item.Symbol,
			"amount": text,
		})
	}

	return map[string]any{
		"result": fmt.Sprintf("%s %s = %s %s", num.Format(amount, 2), from, num.Format(converted, 2), to),
		"info":   info,
		"table":  rows,
	}, nil
}

// loadRates 返回「1 人民币 = ? 单位外币」的映射，优先用未过期的 SQLite 缓存。
func (s *Services) loadRates(ctx context.Context) (map[string]float64, string, time.Time, error) {
	if s.Cfg.CurrencyAPI == "" {
		return nil, "", time.Time{}, fmt.Errorf("未配置 APP_CURRENCY_API")
	}
	// 缓存抓取时间在 RateTTL 内视为未过期，直接复用，避免频繁请求上游
	if cached, source, fetchedAt, ok, err := s.Store.LoadRateCache("CNY", s.Cfg.RateTTL); err == nil && ok {
		return cached, orDefault(source, s.Cfg.CurrencyAPI), fetchedAt, nil
	}

	requestCtx, cancel := context.WithTimeout(ctx, s.Cfg.UpstreamTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(requestCtx, "GET", s.Cfg.CurrencyAPI, nil)
	if err != nil {
		return nil, "", time.Time{}, err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", proxyUserAgent)

	response, err := s.Client.Do(request)
	if err != nil {
		return nil, "", time.Time{}, err
	}
	defer response.Body.Close()

	// 限制响应体最大 2MB，防止异常上游撑爆内存
	payload, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return nil, "", time.Time{}, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, "", time.Time{}, fmt.Errorf("上游返回 HTTP %d", response.StatusCode)
	}
	var data rateResponse
	if err = json.Unmarshal(payload, &data); err != nil {
		return nil, "", time.Time{}, fmt.Errorf("上游返回内容无法解析：%w", err)
	}
	if len(data.Rates) == 0 {
		return nil, "", time.Time{}, fmt.Errorf("上游未返回任何汇率")
	}
	if data.Result != "" && !strings.EqualFold(data.Result, "success") {
		return nil, "", time.Time{}, fmt.Errorf("上游返回 result=%s%s", data.Result, errorTypeSuffix(data.ErrorType))
	}

	// 优先采用上游声明的最后更新时间，缺失时才用本次抓取时间
	fetchedAt := s.Now()
	if data.TimeLastUnix > 0 {
		fetchedAt = time.Unix(data.TimeLastUnix, 0).In(s.Cfg.Timezone)
	}
	source := s.Cfg.CurrencyAPI
	if host := upstreamHost(source); host != "" {
		source = host
	}
	// 回写缓存；即使失败也不影响本次结果，仅下次请求会重新拉取
	if err = s.Store.SaveRateCache("CNY", data.Rates, source); err != nil {
		return data.Rates, source, fetchedAt, nil
	}
	return data.Rates, source, fetchedAt, nil
}

// upstreamHost 提取 URL 中的主机名，用作对外展示的简洁数据源标识。
func upstreamHost(endpoint string) string {
	index := strings.Index(endpoint, "://")
	if index < 0 {
		return ""
	}
	rest := endpoint[index+3:]
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		rest = rest[:slash]
	}
	return rest
}

// errorTypeSuffix 在上游错误信息后追加 error-type 详情；为空则不追加。
func errorTypeSuffix(errorType string) string {
	if strings.TrimSpace(errorType) == "" {
		return ""
	}
	return "，error-type=" + errorType
}
