// Package data 内嵌首次启动时导入 SQLite 的种子 CSV 数据。
package data

import "embed"

// SeedFS 内嵌首次启动时导入 SQLite 的种子数据。
//
// oui.csv 与 port_info.csv 只是常用条目的起步集，
// 需要权威全量数据时用 APP_OUI_FILE / APP_PORT_FILE 指定 IEEE、IANA 的原始 CSV 导入。
//
// 用 embed 把 CSV 编进二进制，部署时无需携带外部数据文件，首次启动即可播种建库。
//
//go:embed *.csv
var SeedFS embed.FS
