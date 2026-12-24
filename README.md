# mycloud-tools-admin

云工具集（`mycloud-tools-web`，Vue 3 + Vite）的 Go 后端，实现《API 接口文档》中
"必须/建议/可选调用后端"的接口。技术栈：Gin + PostgreSQL 16（`pgx/v5/stdlib`，纯 Go 无需 CGO）。

## 快速开始

```bash
go run .                 # 默认监听 :9020，连接 PostgreSQL（首次启动自动建表并幂等播种）
python ../mycloud-tools-package/smoke_test.py   # 逐个接口冒烟测试（脚本在仓库同级 mycloud-tools-package 目录）
```

## 文档

| 文档 | 用途 |
| --- | --- |
| [`docs/项目结构与功能说明.md`](docs/项目结构与功能说明.md) | 目录结构、分层链路、功能清单、数据库、配置项、设计决策与已知限制 |
| [`docs/后端接口文档.md`](docs/后端接口文档.md) | 交付前端：18 个已实现接口的完整契约 + 前端白名单改造方案 + 108 个保持本地的清单 |

前端默认把 `/api` 代理到 `http://127.0.0.1:9020`，且不重写路径，因此后端同时提供
`/api/v1/...`（前端实际路径）与 `/v1/...`（便于 curl 直接调试）两套等价路由。

## 已实现接口（18 个工具 + 自检）

| 分类 | 接口 | 说明 |
| --- | --- | --- |
| 自检 | `GET /api/v1/health` | 前端设置页连通性测试，返回 `status: "ok"` 与各数据表规模 |
| 自检 | `GET /api/v1/stats` | 工具调用热度（tool_usage 表） |
| codec | `GET /api/v1/codec/http-status-lookup` | 状态码检索，keyword 为空返回全部 |
| codec | `GET /api/v1/codec/mime-lookup` | 扩展名 ↔ MIME 双向检索 |
| datetime | `GET /api/v1/datetime/current-timestamp` | 服务器时间与校时偏差（可选 `clientMs`） |
| datetime | `GET /api/v1/datetime/holiday-lookup` | 法定节假日与调休（SQLite 权威数据） |
| calc | `GET /api/v1/calc/currency-converter` | 实时汇率 + 缓存 + 全币种对照表 |
| calc | `POST /api/v1/calc/tax-calculator` | 工资个税 / 年终奖，税率表来自 SQLite |
| crypto | `POST /api/v1/crypto/rsa-keygen` | RSA 密钥对（PEM + JWK） |
| crypto | `POST /api/v1/crypto/argon2-hash` | Argon2id / Argon2i 密码哈希生成与校验 |
| crypto | `POST /api/v1/crypto/scrypt-hash` | scrypt 密码哈希生成与校验 |
| crypto | `POST /api/v1/crypto/pbkdf2-password` | PBKDF2 / Django / Spring / 加盐密码哈希生成与校验 |
| crypto | `GET/POST/DELETE /api/v1/crypto/iso-checksums` | ISO 镜像 SHA-256 校验记录持久化管理 |
| network | `GET /api/v1/network/ip-lookup` | IP 分类/进制 + 归属地（服务端查询并缓存） |
| network | `GET /api/v1/network/ipv6-lookup` | 展开/压缩/分组明细/PTR |
| network | `GET /api/v1/network/dns-lookup` | 直连 DNS 53，支持内网域名与 TTL |
| network | `GET /api/v1/network/domain-resolve` | 最终 IP 与 CNAME 链 |
| network | `GET /api/v1/network/whois-lookup` | RDAP 优先，缺 RDAP 时走 43 端口 whois |
| network | `POST /api/v1/network/ping-test` | 真实 ICMP（无权限时回退 TCP） |
| network | `GET /api/v1/network/http-header-lookup` | 服务端代理，返回完整响应头与重定向链 |
| network | `POST /api/v1/network/user-agent-parse` | UA 解析（浏览器/内核/系统/设备） |
| network | `GET /api/v1/network/mac-address-lookup` | MAC 校验/转换/生成 + OUI 厂商查询 |
| network | `GET /api/v1/network/port-lookup` | 端口检索，支持知名/注册/动态范围过滤 |
| network | `GET /api/v1/network/ssl-cert-check` | 证书链、SAN、有效期、TLS 版本与套件 |

其余 113 个纯计算类接口按《后端接口调用建议》D 档处理，保持前端本地计算；
未实现的接口返回 404，前端开启 `VITE_BACKEND_FALLBACK` 时会自动回退本地实现。

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `APP_ADDR` | `:9020` | 监听地址，需与前端 vite proxy 一致 |
| `APP_DB_DSN` | 空 | 完整 PostgreSQL DSN（设置后优先于分项配置） |
| `APP_DB_HOST` | `127.0.0.1` | PostgreSQL 主机地址（本地开发放 `.env`，Docker 部署用 `host.docker.internal`） |
| `APP_DB_PORT` | `5432` | PostgreSQL 端口 |
| `APP_DB_USER` | `postgres` | PostgreSQL 用户名 |
| `APP_DB_PASSWORD` | `postgres` | PostgreSQL 密码 |
| `APP_DB_NAME` | `mycloud_tools` | PostgreSQL 数据库名 |
| `APP_DB_SSLMODE` | `disable` | PostgreSQL SSL 模式 |
| `APP_DB_MAX_OPEN_CONNS` | `20` | 最大数据库连接数 |
| `APP_DB_MAX_IDLE_CONNS` | `5` | 最大空闲连接数 |
| `APP_GIN_MODE` | `release` | `debug` 可看请求日志 |
| `APP_TIMEZONE` | `Asia/Shanghai` | 所有对外时间按此时区输出 |
| `APP_CURRENCY_API` | `https://open.er-api.com/v6/latest/CNY` | 实时汇率源，留空则只用内置静态汇率 |
| `APP_RATE_TTL` | `1h` | 汇率缓存有效期 |
| `APP_GEO_TTL` | `24h` | IP 归属地缓存有效期 |
| `APP_UPSTREAM_TIMEOUT` | `10s` | 第三方请求超时 |
| `APP_RECORD_USAGE` | `true` | 是否记录工具调用统计 |
| `APP_ACCESS_LOG` | `true` | 是否逐条打印请求日志（方法/状态码/耗时/来源/路径） |
| `APP_ALLOW_PRIVATE_TARGETS` | `false` | 是否允许 ping/证书/头代理探测内网（放开等于提供 SSRF 跳板） |
| `APP_ALLOW_FAKE_IP` | `true` | 是否放行 `198.18.0.0/15` 代理 Fake-IP 网段（宿主机 TUN 代理场景防误拦） |
| `APP_ALLOW_ORIGINS` | `*` | CORS 允许来源，逗号分隔 |
| `APP_OUI_FILE` | 空 | 完整 IEEE OUI CSV 路径，启动时导入覆盖内置 OUI |
| `APP_PORT_FILE` | 空 | 完整 IANA 端口 CSV 路径，启动时导入覆盖内置端口表 |

## 目录结构

```
main.go                  启动装配：config → store → service → handler → router，优雅退出
internal/config          环境变量配置
internal/router          路由注册（/api/v1 与 /v1 双挂载）
internal/handler         HTTP 层：参数收敛、调用 service、统一信封
internal/service         业务逻辑：DNS/whois/TLS/ICMP/汇率/日历/个税/RSA
internal/netx            IP、IPv6、MAC、域名的纯计算工具
internal/store           SQLite：建表、播种、查询、缓存、调用统计
internal/resp            统一响应信封 {code,message,data} 与有序 KV（保证 kv 字段顺序）
internal/param           入参收敛，语义对齐前端 asString/asInt/asBool
internal/data            内置 CSV 数据（HTTP 状态码、MIME、端口、节假日、税率、币种、OUI）
```

19 项接口冒烟测试脚本不在本仓库内，位于同级目录 `../mycloud-tools-package/smoke_test.py`。

## 注意事项

- **路径前缀**：前端 `VITE_API_BASE_URL=/api` + `/v1` + path，代理不重写，故真实路径为 `/api/v1/...`。
- **SSRF 防护**：ping / ssl-cert-check / http-header-lookup 由服务端主动连出，
  默认拒绝内网与回环目标；内网调试需显式设置 `APP_ALLOW_PRIVATE_TARGETS=true`。
- **ICMP 权限**：非特权 UDP ICMP 套接字能测时延与丢包，但拿不到 TTL；
  若以管理员/root 运行可自行改为 raw socket 以补齐 TTL。
- **内网 DNS**：`provider=system` 走操作系统解析器，可解析内网域名；默认 google/cloudflare/aliyun 直连 UDP 53。
- **数据库连接**：通过环境变量或本地 `.env`（可复制 `.env.example`，不入 Git）配置 `APP_DB_HOST` / `APP_DB_PORT` / `APP_DB_USER` / `APP_DB_PASSWORD` / `APP_DB_NAME` 或 `APP_DB_DSN`；Docker 部署使用 `APP_DB_HOST=host.docker.internal`，虚拟机 IP 变化无需改代码。
  运行期实际连接的脱敏目标与各表行数可从 `GET /api/v1/health` 的 `data.db` 查看。

