package service

import (
	"fmt"
	"strings"
	"time"

	"mycloud-tools-admin/internal/resp"
)

// weekdayCN 与前端 datetime/lib.ts 的 WEEKDAY_CN 一致，下标即 time.Weekday()。
var weekdayCN = [...]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}

// CurrentTimestamp 返回服务器当前时间的各种表示；传入 client（毫秒时间戳）时附带校时偏差。
func (s *Services) CurrentTimestamp(clientMs int64) map[string]any {
	now := s.Now()
	_, offsetSeconds := now.Zone()

	result := map[string]any{
		"timestamp":  fmt.Sprint(now.UnixMilli()),
		"seconds":    fmt.Sprint(now.Unix()),
		"serverTime": now.Format("2006-01-02 15:04:05"),
		"iso":        now.Format("2006-01-02T15:04:05-07:00"),
		"utc":        now.UTC().Format("2006-01-02T15:04:05Z"),
		"rfc2822":    now.Format("Mon, 02 Jan 2006 15:04:05 -0700"),
		"timezone":   s.Cfg.Timezone.String(),
		"utcOffset":  formatUTCOffset(offsetSeconds),
		"weekday":    weekdayCN[int(now.Weekday())],
		"dayOfYear":  fmt.Sprint(now.YearDay()),
		"weekOfYear": fmt.Sprint(isoWeek(now)),
	}

	if clientMs > 0 {
		offset := now.UnixMilli() - clientMs
		result["clientTime"] = time.UnixMilli(clientMs).In(s.Cfg.Timezone).Format("2006-01-02 15:04:05")
		result["offset"] = fmt.Sprint(offset)
		result["offsetText"] = describeOffset(offset)
	}
	return result
}

func formatUTCOffset(seconds int) string {
	sign := "+"
	if seconds < 0 {
		sign = "-"
		seconds = -seconds
	}
	return fmt.Sprintf("%s%02d:%02d", sign, seconds/3600, (seconds%3600)/60)
}

func describeOffset(offsetMs int64) string {
	absolute := offsetMs
	if absolute < 0 {
		absolute = -absolute
	}
	if absolute < 1000 {
		return fmt.Sprintf("客户端与服务端相差 %d 毫秒", absolute)
	}
	seconds := absolute / 1000
	if seconds < 60 {
		return fmt.Sprintf("客户端%s服务端 %d 秒", direction(offsetMs), seconds)
	}
	return fmt.Sprintf("客户端%s服务端 %d 分 %d 秒", direction(offsetMs), seconds/60, seconds%60)
}

func direction(offsetMs int64) string {
	if offsetMs >= 0 {
		return "慢于"
	}
	return "快于"
}

// isoWeek 返回 ISO 8601 周数，与前端 dayjs().isoWeek() 一致。
func isoWeek(t time.Time) int {
	_, week := t.ISOWeek()
	return week
}

// Holidays 返回某年的放假安排与统计，数据来自 SQLite（种子数据为 2024—2027）。
func (s *Services) Holidays(year int, keyword string, onlyStatutory bool) (map[string]any, error) {
	if year < 1970 || year > 2100 {
		return nil, resp.OutOfRange("年份需在 1970-2100 之间，当前 %d", year)
	}
	list, swaps, err := s.Store.Holidays(year)
	if err != nil {
		return nil, resp.Internal(err)
	}
	if len(list) == 0 {
		available, yearsErr := s.Store.HolidayYears()
		if yearsErr != nil {
			return nil, resp.Internal(yearsErr)
		}
		return nil, resp.OutOfRange(
			"数据库中暂无 %d 年的放假安排（已有年份：%s）；国务院办公厅一般在每年 11—12 月公布次年安排",
			year, joinInts(available),
		)
	}

	keyword = strings.TrimSpace(keyword)
	today := startOfDay(s.Now())

	rows := make([]map[string]any, 0, len(list))
	for _, item := range list {
		if onlyStatutory && !item.Statutory {
			continue
		}
		if keyword != "" && !strings.Contains(item.Name, keyword) && !strings.Contains(item.Date, keyword) {
			continue
		}
		date := parseDay(item.Date, today.Location())
		rows = append(rows, map[string]any{
			"date":     item.Date,
			"weekday":  weekdayCN[int(date.Weekday())],
			"name":     item.Name,
			"type":     ternary(item.Statutory, "法定假日", "调休放假"),
			"distance": distanceText(date, today),
		})
	}

	statutory := 0
	for _, item := range list {
		if item.Statutory {
			statutory++
		}
	}

	summary := resp.NewKV()
	summary.Set("年份", fmt.Sprint(year))
	summary.Set("放假天数", fmt.Sprintf("%d 天", len(list)))
	summary.Set("法定假日", fmt.Sprintf("%d 天", statutory))
	summary.Set("调休放假", fmt.Sprintf("%d 天", len(list)-statutory))
	summary.Set("调休上班", fmt.Sprintf("%d 天", len(swaps)))
	if len(swaps) > 0 {
		summary.Set("调休上班日期", strings.Join(swaps, "、"))
	}
	summary.Set("本次匹配", fmt.Sprintf("%d 条", len(rows)))
	summary.Set("数据来源", "SQLite holiday / workday_swap 表")

	return map[string]any{"table": rows, "summary": summary}, nil
}

// WorkdayCheck 判断某天是否为工作日，供需要时按日期精确查询。
func (s *Services) WorkdayCheck(date string) (map[string]any, error) {
	day := parseDay(strings.TrimSpace(date), s.Cfg.Timezone)
	year := day.Year()

	list, swaps, err := s.Store.Holidays(year)
	if err != nil {
		return nil, resp.Internal(err)
	}
	key := day.Format("2006-01-02")

	isSwap := containsString(swaps, key)
	var holidayName string
	statutory := false
	for _, item := range list {
		if item.Date == key {
			holidayName = item.Name
			statutory = item.Statutory
			break
		}
	}

	weekend := day.Weekday() == time.Saturday || day.Weekday() == time.Sunday
	workday := true
	reason := "工作日"
	switch {
	case isSwap:
		reason = "调休上班日（周末需上班）"
	case weekend:
		workday = false
		reason = "周末休息"
	case holidayName != "":
		workday = false
		reason = fmt.Sprintf("%s（%s）", holidayName, ternary(statutory, "法定假日", "调休放假"))
	}

	info := resp.NewKV()
	info.Set("日期", key)
	info.Set("星期", weekdayCN[int(day.Weekday())])
	info.Set("是否工作日", ternary(workday, "是", "否"))
	info.Set("判定依据", reason)
	if holidayName != "" {
		info.Set("节日", holidayName)
	}
	info.Set("数据来源", ternary(len(list) > 0, fmt.Sprintf("SQLite（%d 年共 %d 条安排）", year, len(list)), "该年份暂无放假安排数据，仅按周末判定"))

	return map[string]any{"workday": workday, "info": info}, nil
}

func containsString(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func parseDay(text string, location *time.Location) time.Time {
	if parsed, err := time.ParseInLocation("2006-01-02", text, location); err == nil {
		return parsed
	}
	return time.Now().In(location)
}

func distanceText(date, today time.Time) string {
	days := int(date.Sub(today).Hours() / 24)
	switch {
	case days == 0:
		return "今天"
	case days > 0:
		return fmt.Sprintf("%d 天后", days)
	default:
		return fmt.Sprintf("%d 天前", -days)
	}
}

func joinInts(values []int) string {
	if len(values) == 0 {
		return "无"
	}
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, fmt.Sprint(value))
	}
	return strings.Join(parts, "、")
}
