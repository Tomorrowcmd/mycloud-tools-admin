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
		if total > 0 {
			continue
		}
		rows, err := readEmbeddedCSV(step.file)
		if err != nil {
			return fmt.Errorf("读取种子数据 %s 失败: %w", step.file, err)
		}
		if err := s.inTx(func(tx *sql.Tx) error { return step.load(tx, rows) }); err != nil {
			return fmt.Errorf("导入 %s 失败: %w", step.table, err)
		}
		log.Printf("[store] 初始化 %s：%d 条", step.table, len(rows))
	}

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
			port, convErr := strconv.Atoi(portText)
			if convErr != nil || port < 0 || port > 65535 {
				continue
			}
			protocol := strings.ToUpper(strings.TrimSpace(field(row, transportIdx)))
			if protocol == "" {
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

func readEmbeddedCSV(name string) ([][]string, error) {
	file, err := data.SeedFS.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return parseCSV(file)
}

func readCSVFile(path string) (header []string, rows [][]string, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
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

func parseCSV(r io.Reader) ([][]string, error) {
	reader := csv.NewReader(r)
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

func field(row []string, index int) string {
	if index < 0 || index >= len(row) {
		return ""
	}
	return row[index]
}

func indexIgnoreCase(header []string, name string) int {
	for i, column := range header {
		if strings.EqualFold(strings.TrimSpace(column), name) {
			return i
		}
	}
	return -1
}

func filepathBase(path string) string {
	if idx := strings.LastIndexAny(path, `/\`); idx >= 0 {
		return path[idx+1:]
	}
	return path
}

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
