package store

import (
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"

	"mycloud-tools-admin/internal/data"
)

// seed 把内嵌 CSV 导入空表，并按配置导入外部的 IEEE / IANA 全量数据。
// 已有数据的表不会被覆盖，避免抹掉用户手工维护或导入过的内容。
func (s *Store) seed() error {
	steps := []struct {
		table string
		file  string
		load  func(*sql.Tx, [][]string) error
	}{
		{"http_status", "http_status.csv", loadHTTPStatus},
		{"mime_type", "mime_type.csv", loadMIMEType},
		{"port_info", "port_info.csv", loadPortInfo},
		{"holiday", "holiday.csv", loadHoliday},
		{"workday_swap", "workday_swap.csv", loadWorkdaySwap},
		{"tax_bracket", "tax_bracket.csv", loadTaxBracket},
		{"currency", "currency.csv", loadCurrency},
		{"oui_vendor", "oui.csv", loadOui},
	}

	for _, step := range steps {
		total, err := s.count(step.table)
		if err != nil {
			return fmt.Errorf("检查 %s 数据量失败: %w", step.table, err)
		}
		// 幂等判断：表非空则跳过，重启不会覆盖用户手工维护或导入过的数据
		if total > 0 {
			continue
		}
		rows, err := readEmbeddedCSV(step.file)
		if err != nil {
			return fmt.Errorf("读取种子数据 %s 失败: %w", step.file, err)
		}
		// 整表导入放在一个事务里，失败整体回滚，不会留下半份种子数据
		if err := s.inTx(func(tx *sql.Tx) error { return step.load(tx, rows) }); err != nil {
			return fmt.Errorf("导入 %s 失败: %w", step.table, err)
		}
		log.Printf("[store] 初始化 %s：%d 条", step.table, len(rows))
	}

	// 外部 IEEE / IANA 全量数据为可选导入，失败仅记日志，不阻塞启动
	if s.cfg.OuiFile != "" {
		imported, err := s.ImportOuiFile(s.cfg.OuiFile)
		if err != nil {
			log.Printf("[store] 导入 IEEE OUI 文件失败：%v", err)
		} else {
			log.Printf("[store] 从 %s 导入 OUI %d 条", s.cfg.OuiFile, imported)
		}
	}
	if s.cfg.PortFile != "" {
		imported, err := s.ImportPortFile(s.cfg.PortFile)
		if err != nil {
			log.Printf("[store] 导入 IANA 端口文件失败：%v", err)
		} else {
			log.Printf("[store] 从 %s 导入端口 %d 条", s.cfg.PortFile, imported)
		}
	}
	return nil
}

// inTx 在事务中执行 fn，出错回滚、成功提交。
func (s *Store) inTx(fn func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// ImportOuiFile 导入 IEEE 官方 oui.csv（或自定义 prefix,vendor 两列格式），返回写入条数。
func (s *Store) ImportOuiFile(path string) (int, error) {
	header, rows, err := readCSVFile(path)
	if err != nil {
		return 0, err
	}
	prefixIdx, vendorIdx := detectOuiColumns(header)
	inserted := 0
	err = s.inTx(func(tx *sql.Tx) error {
		// upsert：前缀重复时用新文件覆盖 builtin 数据；strftime('%s','now') 以 Unix 秒记录导入时间
		stmt, err := tx.Prepare(`INSERT INTO oui_vendor (prefix, vendor, source, imported_at)
			VALUES (?, ?, ?, strftime('%s','now'))
			ON CONFLICT(prefix) DO UPDATE SET vendor = excluded.vendor, source = excluded.source, imported_at = excluded.imported_at`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, row := range rows {
			prefix := field(row, prefixIdx)
			vendor := strings.TrimSpace(field(row, vendorIdx))
			prefix = normalizeOuiPrefix(prefix)
			// 前缀或厂商名缺失的行跳过；source 记录来源文件名，便于追溯数据出处
			if prefix == "" || vendor == "" {
				continue
			}
			if _, err := stmt.Exec(prefix, vendor, "import:"+filepathBase(path)); err != nil {
				return err
			}
			inserted++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return inserted, nil
}

// ImportPortFile 导入 IANA service-name-port-numbers.csv，返回写入条数。
func (s *Store) ImportPortFile(path string) (int, error) {
	header, rows, err := readCSVFile(path)
	if err != nil {
		return 0, err
	}
	serviceIdx := indexIgnoreCase(header, "Service Name")
	portIdx := indexIgnoreCase(header, "Port Number")
	transportIdx := indexIgnoreCase(header, "Transport Protocol")
	descIdx := indexIgnoreCase(header, "Description")
	// 按表头名定位列而不是写死列序号，容忍 IANA 文件格式微调
	if serviceIdx < 0 || portIdx < 0 {
		return 0, errors.New("文件缺少 Service Name 或 Port Number 列，请确认是 IANA 官方 CSV")
	}
	inserted := 0
	err = s.inTx(func(tx *sql.Tx) error {
		stmt, err := tx.Prepare(`INSERT INTO port_info (port, protocol, service, description)
			VALUES (?, ?, ?, ?)
			ON CONFLICT(port, protocol) DO UPDATE SET service = excluded.service, description = excluded.description`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, row := range rows {
			portText := strings.TrimSpace(field(row, portIdx))
			service := strings.TrimSpace(field(row, serviceIdx))
			if portText == "" || service == "" {
				continue
			}
			// IANA 文件里存在 "1024-65535" 这类区间描述，非法端口号的行直接跳过
			port, convErr := strconv.Atoi(portText)
			if convErr != nil || port < 0 || port > 65535 {
				continue
			}
			protocol := strings.ToUpper(strings.TrimSpace(field(row, transportIdx)))
			if protocol == "" {
				// 协议缺失时默认 TCP，与内置种子数据口径一致
				protocol = "TCP"
			}
			description := strings.TrimSpace(field(row, descIdx))
			if _, err := stmt.Exec(port, protocol, service, description); err != nil {
				return err
			}
			inserted++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return inserted, nil
}

// detectOuiColumns 从表头识别前缀/厂商列下标；找不到时退化为自定义两列格式（第 0、1 列）。
func detectOuiColumns(header []string) (prefixIdx, vendorIdx int) {
	if idx := indexIgnoreCase(header, "Assignment"); idx >= 0 {
		prefixIdx = idx
	}
	if idx := indexIgnoreCase(header, "Organization Name"); idx >= 0 {
		vendorIdx = idx
	}
	if prefixIdx < 0 {
		prefixIdx = 0
	}
	if vendorIdx < 0 {
		vendorIdx = 1
	}
	return prefixIdx, vendorIdx
}

// normalizeOuiPrefix 去掉十六进制以外的字符并统一大写，取前 6 位（24 位 OUI）作为查询键。
func normalizeOuiPrefix(text string) string {
	var builder strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(text)) {
		if (r >= '0' && r <= '9') || (r >= 'A' && r <= 'F') {
			builder.WriteRune(r)
		}
	}
	clean := builder.String()
	if len(clean) < 6 {
		return ""
	}
	return clean[:6]
}

// readEmbeddedCSV 读取内嵌在二进制中的种子 CSV（已去掉表头行）。
func readEmbeddedCSV(name string) ([][]string, error) {
	file, err := data.SeedFS.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return parseCSV(file)
}

// readCSVFile 读取外部 CSV 文件，表头与数据行分开返回。
func readCSVFile(path string) (header []string, rows [][]string, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// 外部文件质量不可控：允许每行列数不一致、容忍不规范的引号
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	header, err = reader.Read()
	if err != nil {
		return nil, nil, err
	}
	for {
		record, readErr := reader.Read()
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return header, rows, readErr
		}
		rows = append(rows, record)
	}
	return header, rows, nil
}

// parseCSV 解析内嵌种子的 CSV 内容，跳过表头行后返回数据行。
func parseCSV(r io.Reader) ([][]string, error) {
	reader := csv.NewReader(r)
	// 同样容忍列数不齐与不规范引号，避免个别种子行格式问题导致整体导入失败
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}
	// 第一行是列名，跳过
	return records[1:], nil
}

// field 按下标安全取列，越界返回空串，调用方无需判空。
func field(row []string, index int) string {
	if index < 0 || index >= len(row) {
		return ""
	}
	return row[index]
}

// indexIgnoreCase 忽略大小写与首尾空白查找列下标，未找到返回 -1。
func indexIgnoreCase(header []string, name string) int {
	for i, column := range header {
		if strings.EqualFold(strings.TrimSpace(column), name) {
			return i
		}
	}
	return -1
}

// filepathBase 从路径中提取文件名，同时兼容 / 与 \ 两种分隔符。
func filepathBase(path string) string {
	if idx := strings.LastIndexAny(path, `/\`); idx >= 0 {
		return path[idx+1:]
	}
	return path
}

// loadHTTPStatus 把 http_status.csv 导入 http_status 表，状态码非法的行跳过。
func loadHTTPStatus(tx *sql.Tx, rows [][]string) error {
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO http_status (code, phrase, chinese, detail) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, row := range rows {
		code, convErr := strconv.Atoi(strings.TrimSpace(field(row, 0)))
		if convErr != nil {
			continue
		}
		if _, err := stmt.Exec(code, field(row, 1), field(row, 2), field(row, 3)); err != nil {
			return err
		}
	}
	return nil
}

// loadMIMEType 把 mime_type.csv 导入 mime_type 表，扩展名统一转小写、去重存储。
func loadMIMEType(tx *sql.Tx, rows [][]string) error {
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO mime_type (ext, mime, descr) VALUES (?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, row := range rows {
		ext := strings.ToLower(strings.TrimSpace(field(row, 0)))
		if ext == "" {
			continue
		}
		if _, err := stmt.Exec(ext, field(row, 1), field(row, 2)); err != nil {
			return err
		}
	}
	return nil
}

// loadPortInfo 把内置 port_info.csv 导入 port_info 表，端口号非法的行跳过。
func loadPortInfo(tx *sql.Tx, rows [][]string) error {
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO port_info (port, protocol, service, description) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, row := range rows {
		port, convErr := strconv.Atoi(strings.TrimSpace(field(row, 0)))
		if convErr != nil {
			continue
		}
		if _, err := stmt.Exec(port, field(row, 1), field(row, 2), field(row, 3)); err != nil {
			return err
		}
	}
	return nil
}

// loadHoliday 把 holiday.csv 导入 holiday 表；年份从日期前 4 位推导，便于按年查询。
func loadHoliday(tx *sql.Tx, rows [][]string) error {
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO holiday (date, year, name, statutory) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, row := range rows {
		date := strings.TrimSpace(field(row, 0))
		if len(date) < 4 {
			continue
		}
		year, convErr := strconv.Atoi(date[:4])
		if convErr != nil {
			continue
		}
		statutory := 0
		if strings.TrimSpace(field(row, 2)) == "1" {
			statutory = 1
		}
		if _, err := stmt.Exec(date, year, field(row, 1), statutory); err != nil {
			return err
		}
	}
	return nil
}

// loadWorkdaySwap 把 workday_swap.csv（调休上班日）导入 workday_swap 表。
func loadWorkdaySwap(tx *sql.Tx, rows [][]string) error {
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO workday_swap (date, year) VALUES (?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, row := range rows {
		date := strings.TrimSpace(field(row, 0))
		if len(date) < 4 {
			continue
		}
		year, convErr := strconv.Atoi(date[:4])
		if convErr != nil {
			continue
		}
		if _, err := stmt.Exec(date, year); err != nil {
			return err
		}
	}
	return nil
}

// loadTaxBracket 把 tax_bracket.csv 导入 tax_bracket 表；上限列为空时以 NULL 存储表示无上限。
func loadTaxBracket(tx *sql.Tx, rows [][]string) error {
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO tax_bracket (scope, seq, min_amount, max_amount, rate, deduction) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, row := range rows {
		scope := strings.TrimSpace(field(row, 0))
		seq, convErr := strconv.Atoi(strings.TrimSpace(field(row, 1)))
		if scope == "" || convErr != nil {
			continue
		}
		min, _ := strconv.ParseFloat(strings.TrimSpace(field(row, 2)), 64)
		rate, _ := strconv.ParseFloat(strings.TrimSpace(field(row, 4)), 64)
		deduction, _ := strconv.ParseFloat(strings.TrimSpace(field(row, 5)), 64)

		// 上限为空保持 nil，写入数据库即 NULL，与 Bracket.Max == nil 的语义对应
		var max any
		if text := strings.TrimSpace(field(row, 3)); text != "" {
			parsed, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return err
			}
			max = parsed
		}
		if _, err := stmt.Exec(scope, seq, min, max, rate, deduction); err != nil {
			return err
		}
	}
	return nil
}

// loadCurrency 把 currency.csv 导入 currency 表；cny 列是对人民币的兜底汇率，实时汇率不可用时使用。
func loadCurrency(tx *sql.Tx, rows [][]string) error {
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO currency (code, name, symbol, cny) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, row := range rows {
		code := strings.ToUpper(strings.TrimSpace(field(row, 0)))
		if code == "" {
			continue
		}
		cny, convErr := strconv.ParseFloat(strings.TrimSpace(field(row, 3)), 64)
		if convErr != nil {
			continue
		}
		if _, err := stmt.Exec(code, field(row, 1), field(row, 2), cny); err != nil {
			return err
		}
	}
	return nil
}

// loadOui 把内置 oui.csv 导入 oui_vendor 表，source 标记为 builtin。
func loadOui(tx *sql.Tx, rows [][]string) error {
	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO oui_vendor (prefix, vendor, source) VALUES (?, ?, 'builtin')`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, row := range rows {
		prefix := normalizeOuiPrefix(field(row, 0))
		vendor := strings.TrimSpace(field(row, 1))
		if prefix == "" || vendor == "" {
			continue
		}
		if _, err := stmt.Exec(prefix, vendor); err != nil {
			return err
		}
	}
	return nil
}
