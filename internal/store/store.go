package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"mycloud-tools-admin/internal/config"
)

// Store 封装 PostgreSQL 连接池（pgx/v5 stdlib 纯 Go 驱动，无需 CGO）。
type Store struct {
	db     *sql.DB
	cfg    *config.Config
	target string
}

// schema 定义全部 PostgreSQL 表结构。所有建表与索引语句均为 IF NOT EXISTS，可幂等重复执行。
const schema = `
CREATE TABLE IF NOT EXISTS schema_meta (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS oui_vendor (
	prefix      TEXT PRIMARY KEY,
	vendor      TEXT NOT NULL,
	source      TEXT NOT NULL DEFAULT 'builtin',
	imported_at BIGINT NOT NULL DEFAULT 0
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
	min_amount DOUBLE PRECISION NOT NULL,
	max_amount DOUBLE PRECISION,
	rate       DOUBLE PRECISION NOT NULL,
	deduction  DOUBLE PRECISION NOT NULL,
	PRIMARY KEY (scope, seq)
);

CREATE TABLE IF NOT EXISTS currency (
	code       TEXT PRIMARY KEY,
	name       TEXT NOT NULL,
	symbol     TEXT NOT NULL,
	cny        DOUBLE PRECISION NOT NULL,
	sort_order INTEGER NOT NULL DEFAULT 0
);

-- 实时汇率缓存：base 固定为 CNY，rates 存 JSON 对象，fetched_at 为 Unix 秒
CREATE TABLE IF NOT EXISTS currency_rate (
	base       TEXT PRIMARY KEY,
	rates      TEXT NOT NULL,
	source     TEXT NOT NULL DEFAULT '',
	fetched_at BIGINT NOT NULL
);

-- IP 归属地缓存，payload 存上游返回的 JSON
CREATE TABLE IF NOT EXISTS ip_geo (
	ip         TEXT PRIMARY KEY,
	payload    TEXT NOT NULL,
	fetched_at BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS tool_usage (
	tool_id      TEXT PRIMARY KEY,
	category     TEXT NOT NULL DEFAULT '',
	calls        INTEGER NOT NULL DEFAULT 0,
	last_used_at BIGINT NOT NULL DEFAULT 0
);

-- ISO 镜像与大文件 SHA-256 校验记录表
CREATE TABLE IF NOT EXISTS iso_checksum (
	id              BIGSERIAL PRIMARY KEY,
	file_name       TEXT NOT NULL,
	file_size       BIGINT NOT NULL DEFAULT 0,
	sha256          TEXT NOT NULL,
	official_sha256 TEXT NOT NULL DEFAULT '',
	matched         INTEGER NOT NULL DEFAULT 0,
	remark          TEXT NOT NULL DEFAULT '',
	created_at      BIGINT NOT NULL,
	updated_at      BIGINT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_iso_checksum_updated ON iso_checksum (updated_at DESC);
`

// Open 连接 PostgreSQL 数据库，配置连接池、执行建表并幂等播种初始数据。
func Open(cfg *config.Config) (*Store, error) {
	dsn := cfg.PostgresDSN()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开 PostgreSQL 连接失败: %w", err)
	}

	maxOpen := cfg.DBMaxOpenConns
	if maxOpen <= 0 {
		maxOpen = 20
	}
	maxIdle := cfg.DBMaxIdleConns
	if maxIdle <= 0 {
		maxIdle = 5
	}
	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("连接 PostgreSQL(%s) 失败: %w", cfg.SafeDBTarget(), err)
	}

	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("初始化 PostgreSQL 表结构失败: %w", err)
	}

	store := &Store{db: db, cfg: cfg, target: cfg.SafeDBTarget()}
	if err := store.seed(); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

// Close 关闭数据库连接池；未打开时调用也安全。
func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

// DB 返回底层 *sql.DB，供需要直接操作数据库的场景使用。
func (s *Store) DB() *sql.DB { return s.db }

// Target 返回脱敏后的数据库连接地址（不含密码），供 /health 展示。
func (s *Store) Target() string { return s.target }

// meta 读取 schema_meta 中的键值，键不存在时返回 false。
func (s *Store) meta(key string) (string, bool) {
	var value string
	err := s.db.QueryRow(`SELECT value FROM schema_meta WHERE key = $1`, key).Scan(&value)
	if err != nil {
		return "", false
	}
	return value, true
}

// setMeta 写入或更新 schema_meta 中的键值对（upsert）。
func (s *Store) setMeta(key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO schema_meta (key, value) VALUES ($1, $2)
		 ON CONFLICT(key) DO UPDATE SET value = EXCLUDED.value`,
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
