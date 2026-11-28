package data

import "embed"

// SeedFS 内嵌首次启动时导入 SQLite 的种子数据。
//
// oui.csv 与 port_info.csv 只是常用条目的起步集，
// 需要权威全量数据时用 APP_OUI_FILE / APP_PORT_FILE 指定 IEEE、IANA 的原始 CSV 导入。
//
//go:embed *.csv
var SeedFS embed.FS
