package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"mycloud-tools-admin/internal/config"
)

// Store 封装 SQLite 连接。SQLite 单写入者的特性下把连接池限制为 1，
// 避免并发写触发 SQLITE_BUSY，读取压力对这个工具站来说可以忽略。
type Store struct {
	db  *sql.DB
	cfg *config.Config
	// absPath 是解析后的数据库绝对路径，供 /health 自报位置，便于运维确认数据落在哪。
	absPath string
}

// schema 定义全部表结构。所有建表语句均为 IF NOT EXISTS，可重复执行，
// 首次启动建表、后续版本升级重跑都不会影响已有数据。
const schema = `
CREATE TABLE IF NOT EXISTS schema_meta (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS oui_vendor (
	prefix     TEXT PRIMARY KEY,
	vendor     TEXT NOT NULL,
	source     TEXT NOT NULL DEFAULT 'builtin',
	imported_at INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS port_info (
	port        INTEGER NOT NULL,
	protocol    TEXT NOT NULL,
	service     TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (port, protocol)
);

CREATE TABLE IF NOT EXISTS http_status (
	code    INTEGER PRIMARY KEY,
	phrase  TEXT NOT NULL,
	chinese TEXT NOT NULL,
	detail  TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS mime_type (
	ext   TEXT PRIMARY KEY,
	mime  TEXT NOT NULL,
	descr TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS holiday (
	date      TEXT PRIMARY KEY,
	year      INTEGER NOT NULL,
	name      TEXT NOT NULL,
	statutory INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_holiday_year ON holiday (year, date);

CREATE TABLE IF NOT EXISTS workday_swap (
	date TEXT PRIMARY KEY,
	year INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_swap_year ON workday_swap (year);

CREATE TABLE IF NOT EXISTS tax_bracket (
	scope      TEXT NOT NULL,
	seq        INTEGER NOT NULL,
	min_amount REAL NOT NULL,
	max_amount REAL,
	rate       REAL NOT NULL,
	deduction  REAL NOT NULL,
	PRIMARY KEY (scope, seq)
);

CREATE TABLE IF NOT EXISTS currency (
	code   TEXT PRIMARY KEY,
	name   TEXT NOT NULL,
	symbol TEXT NOT NULL,
	cny    REAL NOT NULL
);

-- 实时汇率缓存：base 固定为 CNY，rates 存 JSON 对象，fetched_at 为 Unix 秒
CREATE TABLE IF NOT EXISTS currency_rate (
	base       TEXT PRIMARY KEY,
	rates      TEXT NOT NULL,
	source     TEXT NOT NULL DEFAULT '',
	fetched_at INTEGER NOT NULL
);

-- IP 归属地缓存，payload 存上游返回的 JSON
CREATE TABLE IF NOT EXISTS ip_geo (
	ip         TEXT PRIMARY KEY,
	payload    TEXT NOT NULL,
	fetched_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS tool_usage (
	tool_id      TEXT PRIMARY KEY,
	category     TEXT NOT NULL DEFAULT '',
	calls        INTEGER NOT NULL DEFAULT 0,
	last_used_at INTEGER NOT NULL DEFAULT 0
);

-- ISO 镜像与大文件 SHA-256 校验记录表
CREATE TABLE IF NOT EXISTS iso_checksum (
	id              INTEGER PRIMARY KEY AUTOINCREMENT,
	file_name       TEXT NOT NULL,
	file_size       INTEGER NOT NULL DEFAULT 0,
	sha256          TEXT NOT NULL,
	official_sha256 TEXT NOT NULL DEFAULT '',
	matched         INTEGER NOT NULL DEFAULT 0,
	remark          TEXT NOT NULL DEFAULT '',
	created_at      INTEGER NOT NULL,
	updated_at      INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_iso_checksum_updated ON iso_checksum (updated_at DESC);
`

// Open 打开数据库文件（必要时创建父目录），执行建表并播种初始数据。
func Open(cfg *config.Config) (*Store, error) {
	path := cfg.DBPath
	if parent := filepath.Dir(path); parent != "" && parent != "." {
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return nil, fmt.Errorf("创建数据库目录失败: %w", err)
		}
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("解析数据库路径失败: %w", err)
	}

	// DSN 携带四个 pragma，各有明确目的：
	//   journal_mode(WAL)：写时允许并发读，适合工具站读多写少的场景；
	//   busy_timeout(5000)：遇锁最多等 5 秒再放弃，而不是立即报 SQLITE_BUSY；
	//   synchronous(NORMAL)：WAL 模式下以少量持久性换写入性能，崩溃时仍不损坏数据库；
	//   foreign_keys(ON)：SQLite 默认关闭外键约束，必须逐连接显式开启。
	dsn := fmt.Sprintf(
		"file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)",
		// DSN 中路径使用 / 分隔，Windows 下的反斜杠需要先转换
		filepath.ToSlash(absolute),
	)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开 SQLite 失败: %w", err)
	}
	// SQLite 是单写入者：连接池限制为 1 可避免并发写触发 SQLITE_BUSY（见 Store 类型注释）
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	// sql.Open 只校验参数不触碰文件，Ping 才真正打开数据库确认可用
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("连接 SQLite 失败: %w", err)
	}
	// 建表语句均为 IF NOT EXISTS，重复执行是幂等的
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("初始化表结构失败: %w", err)
	}

	store := &Store{db: db, cfg: cfg, absPath: absolute}
	// 播种是幂等的：已有数据的表会跳过，重启不会覆盖
	if err := store.seed(); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

// Close 关闭数据库连接；未打开时调用也安全。
func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

// DB 返回底层 *sql.DB，供需要直接操作数据库的场景使用。
func (s *Store) DB() *sql.DB { return s.db }

// Path 返回数据库文件的绝对路径（相对路径已按启动时的工作目录解析）。
func (s *Store) Path() string { return s.absPath }

// meta 读取 schema_meta 中的键值，键不存在时返回 false。
func (s *Store) meta(key string) (string, bool) {
	var value string
	err := s.db.QueryRow(`SELECT value FROM schema_meta WHERE key = ?`, key).Scan(&value)
	if err != nil {
		return "", false
	}
	return value, true
}

// setMeta 写入或更新 schema_meta 中的键值对（upsert）。
func (s *Store) setMeta(key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO schema_meta (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key, value,
	)
	return err
}

// count 返回指定表的行数，用于播种前的幂等判断与 /health 统计。
func (s *Store) count(table string) (int, error) {
	var total int
	err := s.db.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM %s`, table)).Scan(&total)
	return total, err
}

// dataTables 是需要对外汇报规模的表，顺序即 /health 输出顺序。
var dataTables = []string{
	"oui_vendor",
	"port_info",
	"http_status",
	"mime_type",
	"holiday",
	"workday_swap",
	"tax_bracket",
	"currency",
	"tool_usage",
	"iso_checksum",
}

// TableCounts 返回各基础数据表的行数，用于 /health 自检。
func (s *Store) TableCounts() (map[string]int, error) {
	counts := make(map[string]int, len(dataTables))
	for _, table := range dataTables {
		total, err := s.count(table)
		if err != nil {
			return nil, fmt.Errorf("统计 %s 行数失败: %w", table, err)
		}
		counts[table] = total
	}
	return counts, nil
}
