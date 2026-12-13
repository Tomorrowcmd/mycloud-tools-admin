package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// PortRow 是端口查询的一行，字段名对应前端表格列 port / protocol / service / category / description。
type PortRow struct {
	Port        int    `json:"port"`
	Protocol    string `json:"protocol"`
	Service     string `json:"service"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

// StatusRow 对应前端状态码表格列 code / phrase / chinese / category / detail。
type StatusRow struct {
	Code     int    `json:"code"`
	Phrase   string `json:"phrase"`
	Chinese  string `json:"chinese"`
	Category string `json:"category"`
	Detail   string `json:"detail"`
}

// MIMERow 对应前端 MIME 表格列 ext / mime / desc。
type MIMERow struct {
	Ext  string `json:"ext"`
	MIME string `json:"mime"`
	Desc string `json:"desc"`
}

// Holiday 是一条放假安排。
type Holiday struct {
	Date      string `json:"date"`
	Name      string `json:"name"`
	Statutory bool   `json:"statutory"`
}

// Bracket 是一段税率区间，Max 为 nil 表示无上限。
type Bracket struct {
	Min       float64  `json:"min"`
	Max       *float64 `json:"max"`
	Rate      float64  `json:"rate"`
	Deduction float64  `json:"deduction"`
}

// Currency 是一个币种的静态信息。
type Currency struct {
	Code   string  `json:"code"`
	Name   string  `json:"name"`
	Symbol string  `json:"symbol"`
	CNY    float64 `json:"cny"`
}

// UsageRow 是工具调用统计。
type UsageRow struct {
	ToolID     string `json:"toolId"`
	Category   string `json:"category"`
	Calls      int    `json:"calls"`
	LastUsedAt string `json:"lastUsedAt"`
}

// ISOChecksumRow 是 ISO 镜像或大文件的 SHA-256 校验记录。
// Matched 取值：0=未填写官网哈希（待对比），1=一致通过，2=不一致失败。
type ISOChecksumRow struct {
	ID             int64  `json:"id"`
	FileName       string `json:"fileName"`
	FileSize       int64  `json:"fileSize"`
	SHA256         string `json:"sha256"`
	OfficialSHA256 string `json:"officialSha256"`
	Matched        int    `json:"matched"`
	Remark         string `json:"remark"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

// maxLookupRows 限制单次查询返回的行数，导入 IANA 全量表后 keyword 为空时不至于吐出上万条。
const maxLookupRows = 500

// SearchPorts 按关键词与端口范围检索端口库，返回结果行、匹配数与库总条数。
func (s *Store) SearchPorts(keyword, scope string) (rows []PortRow, matched, total int, err error) {
	query := `SELECT port, protocol, service, description FROM port_info WHERE 1 = 1`
	args := []any{}

	// scope 对应前端范围下拉框，分段边界与 IANA 端口分类一致
	switch scope {
	case "well":
		query += ` AND port <= 1023`
	case "registered":
		query += ` AND port > 1023 AND port <= 49151`
	case "dynamic":
		query += ` AND port > 49151`
	}
	if keyword != "" {
		// 端口号转成文本也参与匹配，这样搜 "443" 能命中；service 侧 LOWER 匹配，与 handler 传入的小写一致
		query += ` AND (CAST(port AS TEXT) LIKE ? OR LOWER(service) LIKE ? OR description LIKE ?)`
		like := "%" + strings.ToLower(keyword) + "%"
		args = append(args, like, like, like)
	}
	// 多取 1 行用于感知结果被截断，但对外最多只返回 maxLookupRows 行
	query += ` ORDER BY port, protocol LIMIT ?`
	args = append(args, maxLookupRows+1)

	cursor, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, 0, err
	}
	defer cursor.Close()

	for cursor.Next() {
		var row PortRow
		if err := cursor.Scan(&row.Port, &row.Protocol, &row.Service, &row.Description); err != nil {
			return nil, 0, 0, err
		}
		// 分类由端口号在应用层计算，避免在库中冗余存储
		row.Category = portCategory(row.Port)
		rows = append(rows, row)
	}
	if err := cursor.Err(); err != nil {
		return nil, 0, 0, err
	}
	if len(rows) > maxLookupRows {
		rows = rows[:maxLookupRows]
	}
	matched = len(rows)

	// total 用于生成「端口库共 X 条」的统计文案
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM port_info`).Scan(&total); err != nil {
		return nil, 0, 0, err
	}
	return rows, matched, total, nil
}

// portCategory 按 IANA 规则分类：0-1023 知名端口，1024-49151 注册端口，其余为动态端口。
func portCategory(port int) string {
	switch {
	case port <= 1023:
		return "知名端口"
	case port <= 49151:
		return "注册端口"
	default:
		return "动态端口"
	}
}

// SearchHTTPStatus 按状态码、短语、中文名或详情检索 HTTP 状态码表。
func (s *Store) SearchHTTPStatus(keyword string) ([]StatusRow, error) {
	query := `SELECT code, phrase, chinese, detail FROM http_status`
	args := []any{}
	if keyword != "" {
		query += ` WHERE CAST(code AS TEXT) LIKE ? OR LOWER(phrase) LIKE ? OR chinese LIKE ? OR detail LIKE ?`
		like := "%" + strings.ToLower(keyword) + "%"
		args = append(args, like, like, like, like)
	}
	query += ` ORDER BY code LIMIT ?`
	args = append(args, maxLookupRows+1)

	cursor, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer cursor.Close()

	rows := make([]StatusRow, 0, 64)
	for cursor.Next() {
		var row StatusRow
		if err := cursor.Scan(&row.Code, &row.Phrase, &row.Chinese, &row.Detail); err != nil {
			return nil, err
		}
		// 分类按状态码百位数在应用层分组
		row.Category = statusCategory(row.Code)
		rows = append(rows, row)
	}
	if len(rows) > maxLookupRows {
		rows = rows[:maxLookupRows]
	}
	return rows, cursor.Err()
}

// statusCategory 按状态码百位数分组，返回中文分类名。
func statusCategory(code int) string {
	switch {
	case code < 200:
		return "1xx 信息"
	case code < 300:
		return "2xx 成功"
	case code < 400:
		return "3xx 重定向"
	case code < 500:
		return "4xx 客户端错误"
	default:
		return "5xx 服务端错误"
	}
}

// SearchMIME 按扩展名、MIME 类型或描述检索 MIME 表。
func (s *Store) SearchMIME(keyword string) ([]MIMERow, error) {
	query := `SELECT ext, mime, descr FROM mime_type`
	args := []any{}
	if keyword != "" {
		query += ` WHERE ext LIKE ? OR LOWER(mime) LIKE ? OR descr LIKE ?`
		like := "%" + strings.ToLower(keyword) + "%"
		args = append(args, like, like, like)
	}
	query += ` ORDER BY ext LIMIT ?`
	args = append(args, maxLookupRows+1)

	cursor, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer cursor.Close()

	rows := make([]MIMERow, 0, 128)
	for cursor.Next() {
		var row MIMERow
		if err := cursor.Scan(&row.Ext, &row.MIME, &row.Desc); err != nil {
			return nil, err
		}
		// 库中扩展名不带点存储，输出时补 "." 与前端展示习惯一致
		row.Ext = "." + row.Ext
		rows = append(rows, row)
	}
	if len(rows) > maxLookupRows {
		rows = rows[:maxLookupRows]
	}
	return rows, cursor.Err()
}

// LookupOui 按 6 位十六进制前缀查厂商，未收录时返回 ok = false。
func (s *Store) LookupOui(prefix string) (vendor string, ok bool, err error) {
	// OUI 是 MAC 地址的前 24 位（6 位十六进制）；库中统一存大写，查询前先转换
	err = s.db.QueryRow(`SELECT vendor FROM oui_vendor WHERE prefix = ?`, strings.ToUpper(prefix)).Scan(&vendor)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return vendor, true, nil
}

// OuiCount 返回已收录的 OUI 条数，用于在结果里说明数据规模。
func (s *Store) OuiCount() (int, error) {
	var total int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM oui_vendor`).Scan(&total)
	return total, err
}

// Holidays 返回某年的放假安排与调休上班日。
func (s *Store) Holidays(year int) ([]Holiday, []string, error) {
	cursor, err := s.db.Query(`SELECT date, name, statutory FROM holiday WHERE year = ? ORDER BY date`, year)
	if err != nil {
		return nil, nil, err
	}
	defer cursor.Close()

	holidays := make([]Holiday, 0, 32)
	for cursor.Next() {
		var item Holiday
		var statutory int
		if err := cursor.Scan(&item.Date, &item.Name, &statutory); err != nil {
			return nil, nil, err
		}
		item.Statutory = statutory == 1
		holidays = append(holidays, item)
	}
	if err := cursor.Err(); err != nil {
		return nil, nil, err
	}

	swapCursor, err := s.db.Query(`SELECT date FROM workday_swap WHERE year = ? ORDER BY date`, year)
	if err != nil {
		return nil, nil, err
	}
	defer swapCursor.Close()

	swaps := make([]string, 0, 8)
	for swapCursor.Next() {
		var date string
		if err := swapCursor.Scan(&date); err != nil {
			return nil, nil, err
		}
		swaps = append(swaps, date)
	}
	return holidays, swaps, swapCursor.Err()
}

// HolidayYears 返回库中已有放假安排的年份，用于在缺少数据时给出可读提示。
func (s *Store) HolidayYears() ([]int, error) {
	cursor, err := s.db.Query(`SELECT DISTINCT year FROM holiday ORDER BY year`)
	if err != nil {
		return nil, err
	}
	defer cursor.Close()

	years := make([]int, 0, 8)
	for cursor.Next() {
		var year int
		if err := cursor.Scan(&year); err != nil {
			return nil, err
		}
		years = append(years, year)
	}
	return years, cursor.Err()
}

// TaxBrackets 返回指定口径（monthly / annual）的税率表，按 seq 升序。
func (s *Store) TaxBrackets(scope string) ([]Bracket, error) {
	cursor, err := s.db.Query(
		`SELECT min_amount, max_amount, rate, deduction FROM tax_bracket WHERE scope = ? ORDER BY seq`,
		scope,
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close()

	brackets := make([]Bracket, 0, 8)
	for cursor.Next() {
		var item Bracket
		var max sql.NullFloat64
		if err := cursor.Scan(&item.Min, &max, &item.Rate, &item.Deduction); err != nil {
			return nil, err
		}
		// max_amount 在库中为 NULL 表示该档无上限，用 nil 指针表达
		if max.Valid {
			value := max.Float64
			item.Max = &value
		}
		brackets = append(brackets, item)
	}
	return brackets, cursor.Err()
}

// Currencies 返回全部币种，顺序即 currency.csv 中的顺序（按 code 排序输出，保证稳定）。
func (s *Store) Currencies() ([]Currency, error) {
	// 按 rowid 排序即保持 CSV 导入顺序，与前端币种下拉框顺序一致
	cursor, err := s.db.Query(`SELECT code, name, symbol, cny FROM currency ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	defer cursor.Close()

	list := make([]Currency, 0, 32)
	for cursor.Next() {
		var item Currency
		if err := cursor.Scan(&item.Code, &item.Name, &item.Symbol, &item.CNY); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, cursor.Err()
}

// LoadRateCache 读取汇率缓存，未命中或已过期时 ok = false。
func (s *Store) LoadRateCache(base string, ttl time.Duration) (rates map[string]float64, source string, fetchedAt time.Time, ok bool, err error) {
	var payload string
	var unix int64
	err = s.db.QueryRow(`SELECT rates, source, fetched_at FROM currency_rate WHERE base = ?`, base).
		Scan(&payload, &source, &unix)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", time.Time{}, false, nil
	}
	if err != nil {
		return nil, "", time.Time{}, false, err
	}
	fetchedAt = time.Unix(unix, 0)
	// ttl <= 0 表示永不过期；过期时仍返回 source / fetchedAt，便于上层展示「上次更新时间」
	if ttl > 0 && time.Since(fetchedAt) > ttl {
		return nil, source, fetchedAt, false, nil
	}
	if err := json.Unmarshal([]byte(payload), &rates); err != nil {
		// 缓存内容损坏时按未命中处理，让上层重新拉取，不向上抛错
		return nil, source, fetchedAt, false, nil
	}
	return rates, source, fetchedAt, true, nil
}

// SaveRateCache 写入汇率缓存。
func (s *Store) SaveRateCache(base string, rates map[string]float64, source string) error {
	payload, err := json.Marshal(rates)
	if err != nil {
		return err
	}
	// 每个 base 只保留一行，upsert 覆盖旧汇率与抓取时间
	_, err = s.db.Exec(
		`INSERT INTO currency_rate (base, rates, source, fetched_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT(base) DO UPDATE SET rates = excluded.rates, source = excluded.source, fetched_at = excluded.fetched_at`,
		base, string(payload), source, time.Now().Unix(),
	)
	return err
}

// LoadGeoCache 读取 IP 归属地缓存。
func (s *Store) LoadGeoCache(ip string, ttl time.Duration) (payload []byte, fetchedAt time.Time, ok bool, err error) {
	var text string
	var unix int64
	err = s.db.QueryRow(`SELECT payload, fetched_at FROM ip_geo WHERE ip = ?`, ip).Scan(&text, &unix)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, time.Time{}, false, nil
	}
	if err != nil {
		return nil, time.Time{}, false, err
	}
	fetchedAt = time.Unix(unix, 0)
	// ttl <= 0 表示永不过期；过期后由上层重新请求上游并覆盖本行
	if ttl > 0 && time.Since(fetchedAt) > ttl {
		return nil, fetchedAt, false, nil
	}
	return []byte(text), fetchedAt, true, nil
}

// SaveGeoCache 写入 IP 归属地缓存。
func (s *Store) SaveGeoCache(ip string, payload []byte) error {
	// 每个 IP 只保留一行，upsert 覆盖旧的归属地结果与抓取时间
	_, err := s.db.Exec(
		`INSERT INTO ip_geo (ip, payload, fetched_at) VALUES (?, ?, ?)
		 ON CONFLICT(ip) DO UPDATE SET payload = excluded.payload, fetched_at = excluded.fetched_at`,
		ip, string(payload), time.Now().Unix(),
	)
	return err
}

// BumpUsage 累加某个工具的调用次数并刷新最近使用时间。
func (s *Store) BumpUsage(toolID, category string) error {
	// 首次调用插入计数 1，之后在已有行上自增，一条语句完成、无需先查后写
	_, err := s.db.Exec(
		`INSERT INTO tool_usage (tool_id, category, calls, last_used_at) VALUES (?, ?, 1, ?)
		 ON CONFLICT(tool_id) DO UPDATE SET calls = calls + 1, last_used_at = excluded.last_used_at`,
		toolID, category, time.Now().Unix(),
	)
	return err
}

// Usage 返回调用统计，limit <= 0 时返回全部。
func (s *Store) Usage(limit int) ([]UsageRow, error) {
	// 按调用次数降序、再按最近使用时间降序，热度最高的工具排在最前
	query := `SELECT tool_id, category, calls, last_used_at FROM tool_usage ORDER BY calls DESC, last_used_at DESC`
	args := []any{}
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}
	cursor, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer cursor.Close()

	rows := make([]UsageRow, 0, 32)
	for cursor.Next() {
		var row UsageRow
		var lastUsed int64
		if err := cursor.Scan(&row.ToolID, &row.Category, &row.Calls, &lastUsed); err != nil {
			return nil, err
		}
		// 0 表示从未使用过，保持空串由前端展示占位文案
		if lastUsed > 0 {
			row.LastUsedAt = time.Unix(lastUsed, 0).Format("2006-01-02 15:04:05")
		}
		rows = append(rows, row)
	}
	return rows, cursor.Err()
}

// ListISOChecksums 按关键词检索已保存的 ISO 校验记录，按最近更新时间倒序返回。
func (s *Store) ListISOChecksums(keyword string, limit int) ([]ISOChecksumRow, int, error) {
	if limit <= 0 || limit > maxLookupRows {
		limit = 200
	}
	query := `SELECT id, file_name, file_size, sha256, official_sha256, matched, remark, created_at, updated_at FROM iso_checksum`
	args := []any{}
	trimmed := strings.TrimSpace(strings.ToLower(keyword))
	if trimmed != "" {
		query += ` WHERE LOWER(file_name) LIKE ? OR LOWER(sha256) LIKE ? OR LOWER(official_sha256) LIKE ? OR LOWER(remark) LIKE ?`
		like := "%" + trimmed + "%"
		args = append(args, like, like, like, like)
	}
	query += ` ORDER BY updated_at DESC, id DESC LIMIT ?`
	args = append(args, limit)

	cursor, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close()

	rows := make([]ISOChecksumRow, 0, 32)
	for cursor.Next() {
		var row ISOChecksumRow
		var createdUnix, updatedUnix int64
		if err := cursor.Scan(
			&row.ID, &row.FileName, &row.FileSize, &row.SHA256,
			&row.OfficialSHA256, &row.Matched, &row.Remark, &createdUnix, &updatedUnix,
		); err != nil {
			return nil, 0, err
		}
		if createdUnix > 0 {
			row.CreatedAt = time.Unix(createdUnix, 0).In(s.cfg.Timezone).Format("2006-01-02 15:04:05")
		}
		if updatedUnix > 0 {
			row.UpdatedAt = time.Unix(updatedUnix, 0).In(s.cfg.Timezone).Format("2006-01-02 15:04:05")
		}
		rows = append(rows, row)
	}
	if err := cursor.Err(); err != nil {
		return nil, 0, err
	}

	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM iso_checksum`).Scan(&total); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// SaveISOChecksum 新增或更新一条 ISO 镜像 SHA-256 校验记录。
// 若传入 ID > 0 则按 ID 更新；否则若同文件名且同 SHA-256 的记录已存在则原地更新，避免重复堆积。
func (s *Store) SaveISOChecksum(input ISOChecksumRow) (ISOChecksumRow, error) {
	now := time.Now().Unix()
	sha := strings.ToLower(strings.TrimSpace(input.SHA256))
	official := strings.ToLower(strings.TrimSpace(input.OfficialSHA256))
	matched := 0
	if official != "" {
		if official == sha {
			matched = 1
		} else {
			matched = 2
		}
	}

	targetID := input.ID
	if targetID <= 0 {
		var existingID int64
		err := s.db.QueryRow(
			`SELECT id FROM iso_checksum WHERE file_name = ? AND sha256 = ? LIMIT 1`,
			input.FileName, sha,
		).Scan(&existingID)
		if err == nil {
			targetID = existingID
		} else if !errors.Is(err, sql.ErrNoRows) {
			return ISOChecksumRow{}, err
		}
	}

	if targetID > 0 {
		_, err := s.db.Exec(
			`UPDATE iso_checksum
			 SET file_name = ?, file_size = ?, sha256 = ?, official_sha256 = ?, matched = ?, remark = ?, updated_at = ?
			 WHERE id = ?`,
			input.FileName, input.FileSize, sha, official, matched, input.Remark, now, targetID,
		)
		if err != nil {
			return ISOChecksumRow{}, err
		}
		return s.getISOChecksumByID(targetID)
	}

	res, err := s.db.Exec(
		`INSERT INTO iso_checksum (file_name, file_size, sha256, official_sha256, matched, remark, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		input.FileName, input.FileSize, sha, official, matched, input.Remark, now, now,
	)
	if err != nil {
		return ISOChecksumRow{}, err
	}
	newID, err := res.LastInsertId()
	if err != nil {
		return ISOChecksumRow{}, err
	}
	return s.getISOChecksumByID(newID)
}

func (s *Store) getISOChecksumByID(id int64) (ISOChecksumRow, error) {
	var row ISOChecksumRow
	var createdUnix, updatedUnix int64
	err := s.db.QueryRow(
		`SELECT id, file_name, file_size, sha256, official_sha256, matched, remark, created_at, updated_at
		 FROM iso_checksum WHERE id = ?`,
		id,
	).Scan(
		&row.ID, &row.FileName, &row.FileSize, &row.SHA256,
		&row.OfficialSHA256, &row.Matched, &row.Remark, &createdUnix, &updatedUnix,
	)
	if err != nil {
		return ISOChecksumRow{}, err
	}
	row.CreatedAt = time.Unix(createdUnix, 0).In(s.cfg.Timezone).Format("2006-01-02 15:04:05")
	row.UpdatedAt = time.Unix(updatedUnix, 0).In(s.cfg.Timezone).Format("2006-01-02 15:04:05")
	return row, nil
}

// DeleteISOChecksum 按 ID 删除校验记录，返回值表示是否命中并删除。
func (s *Store) DeleteISOChecksum(id int64) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM iso_checksum WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	return affected > 0, err
}
