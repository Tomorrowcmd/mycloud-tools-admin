### HTTP 状态码查询 `GET /api/v1/codec/http-status-lookup`

查询 HTTP 状态码含义，支持按码值或关键词过滤

> keyword 为空时返回全部状态码

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `keyword` | string | 否 | 空字符串 | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `table` | object[] | 状态码（列：`code`, `phrase`, `chinese`, `category`, `detail`） |

**示例请求**

```http
GET /api/v1/codec/http-status-lookup?keyword=404
```


<!-- ======== -->

### MIME 类型查询 `GET /api/v1/codec/mime-lookup`

文件扩展名与 MIME 类型双向查询

> keyword 为空时返回全部映射

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `keyword` | string | 否 | 空字符串 | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `table` | object[] | MIME 映射（列：`ext`, `mime`, `desc`） |

**示例请求**

```http
GET /api/v1/codec/mime-lookup?keyword=png
```


<!-- ======== -->

### 当前时间戳 `GET /api/v1/datetime/current-timestamp`

实时显示当前 Unix 时间戳与各种时间表示形式

> 返回服务器时间与本地时间差异，便于校时

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |


<!-- ======== -->

### 节假日查询 `GET /api/v1/datetime/holiday-lookup`

查询中国法定节假日与调休安排，判断某天是否放假

> year 为空时返回当年；后端可由 SQLite 提供权威放假安排

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `year` | integer | 否 | 2026 | — |
| `keyword` | string | 否 | 空字符串 | — |
| `onlyStatutory` | boolean | 否 | false | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `table` | object[] | 节假日安排（列：`date`, `weekday`, `name`, `type`, `distance`） |
| `summary` | object<string, string> | 统计 |

**示例请求**

```http
GET /api/v1/datetime/holiday-lookup
```


<!-- ======== -->

### RSA 密钥生成 `POST /api/v1/crypto/rsa-keygen`

生成 RSA 公钥/私钥（PEM 与 JWK），支持加密与签名两种用途

> 生产环境建议由后端生成并安全存储私钥

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `modulusLength` | integer | 否 | 2048 | — |
| `usage` | string | 否 | `encrypt` | encrypt / sign |
| `hash` | string | 否 | `SHA-256` | SHA-256 / SHA-384 / SHA-512 |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `publicKey` | string | 公钥（PEM） |
| `privateKey` | string | 私钥（PEM） |
| `jwk` | string | 公钥 JWK |
| `info` | object<string, string> | 密钥信息 |

**示例请求**

```http
POST /api/v1/crypto/rsa-keygen
Content-Type: application/json

{
  "modulusLength": 2048,
  "usage": "encrypt"
}
```


<!-- ======== -->

### IP 地址查询 `GET /api/v1/network/ip-lookup`

IP 基础信息：类型、分类、进制表示，可选联网查询归属地

> 后端返回归属地、ASN 与运营商信息

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `ip` | string | 是 | `192.168.1.100` | — |
| `remote` | boolean | 否 | true | — |
| `self` | boolean | 否 | false | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `address` | string | IP |
| `info` | object<string, string> | 本地分析 |
| `geo` | object<string, string> | 归属地信息 |

**示例请求**

```http
GET /api/v1/network/ip-lookup?ip=192.168.1.100&remote=false
```


<!-- ======== -->

### IPv6 查询 `GET /api/v1/network/ipv6-lookup`

IPv6 地址展开、压缩、类型判断与反向解析域名

> 后端可补充 PTR 与归属地信息

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `input` | string | 是 | `2001:db8::1` | — |
| `prefix` | integer | 否 | 64 | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `result` | object<string, string> | 地址表示 |
| `groups` | object[] | 分组明细（列：`index`, `hex`, `binary`, `decimal`） |
| `info` | object<string, string> | 分析 |

**示例请求**

```http
GET /api/v1/network/ipv6-lookup?input=2001%3Adb8%3A%3A1
```


<!-- ======== -->

### DNS 查询 `GET /api/v1/network/dns-lookup`

查询 A、AAAA、MX、TXT、NS、SOA 等记录（浏览器直连 DoH）

> 后端使用系统解析器，可查询内网域名

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `domain` | string | 是 | `example.com` | — |
| `types` | string[] | 否 | ["A","AAAA","MX","TXT","NS"] | A / AAAA / CNAME / MX / TXT / NS / SOA / PTR / CAA / SRV |
| `provider` | string | 否 | `google` | google / cloudflare / aliyun |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `table` | object[] | 解析结果（列：`type`, `name`, `ttl`, `data`） |
| `status` | object<string, string> | 查询状态 |

**示例请求**

```http
GET /api/v1/network/dns-lookup?domain=example.com
```


<!-- ======== -->

### 域名解析查询 `GET /api/v1/network/domain-resolve`

查询域名最终解析到的 IP 与 CNAME 链

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `domain` | string | 是 | `www.wikipedia.org` | — |
| `provider` | string | 否 | `google` | google / cloudflare / aliyun |
| `ipv6` | boolean | 否 | true | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `ips` | string[] | 解析到的 IP |
| `chain` | string[] | CNAME 链 |
| `detail` | object<string, string> | 详情 |

**示例请求**

```http
GET /api/v1/network/domain-resolve
```


<!-- ======== -->

### Whois 查询 `GET /api/v1/network/whois-lookup`

通过 RDAP 查询域名注册信息（注册商、时间、状态、NS）

> 后端使用 43 端口 Whois，可查询 RDAP 未覆盖的 TLD

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `domain` | string | 是 | `example.com` | — |
| `raw` | boolean | 否 | false | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `info` | object<string, string> | 注册信息 |
| `events` | object[] | 时间线（列：`action`, `date`） |
| `rawJson` | string | 原始数据 |

**示例请求**

```http
GET /api/v1/network/whois-lookup
```


<!-- ======== -->

### Ping 测试 `POST /api/v1/network/ping-test`

通过 HTTP 探测目标可达性与往返延迟（浏览器无法发送 ICMP）

> 后端使用真实 ICMP，返回 TTL 与丢包率

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `target` | string | 是 | `https://www.baidu.com` | — |
| `count` | integer | 否 | 5 | — |
| `interval` | integer | 否 | 500 | — |
| `timeout` | integer | 否 | 3000 | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `summary` | object<string, string> | 统计 |
| `table` | object[] | 探测明细（列：`seq`, `status`, `ms`, `time`） |
| `note` | string | 说明 |

**示例请求**

```http
POST /api/v1/network/ping-test
Content-Type: application/json

{}
```


<!-- ======== -->

### HTTP Header 查询 `GET /api/v1/network/http-header-lookup`

发起真实请求查看可读取的响应头、状态码与耗时

> 后端代理请求，返回完整响应头与重定向链

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `url` | string | 是 | `https://httpbin.org/get` | — |
| `method` | string | 否 | `GET` | GET / HEAD |
| `headers` | string | 否 | `Accept: application/json` | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `summary` | object<string, string> | 响应概要 |
| `table` | object[] | 可读响应头（列：`name`, `value`） |
| `note` | string | 说明 |

**示例请求**

```http
GET /api/v1/network/http-header-lookup?url=https%3A%2F%2Fhttpbin.org%2Fget
```


<!-- ======== -->

### User-Agent 解析 `POST /api/v1/network/user-agent-parse`

解析 UA 字符串，识别浏览器、内核、操作系统与设备类型

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `ua` | string | 是 | 空字符串 | — |
| `useCurrent` | boolean | 否 | true | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `summary` | object<string, string> | 识别结果 |
| `raw` | string | 原始 UA |

**示例请求**

```http
POST /api/v1/network/user-agent-parse
Content-Type: application/json

{
  "useCurrent": false,
  "ua": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
}
```


<!-- ======== -->

### MAC 地址查询 `GET /api/v1/network/mac-address-lookup`

MAC 地址格式校验与转换，识别厂商前缀与地址属性

> 后端持有完整 IEEE OUI 库，可返回准确厂商

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `mode` | string | 否 | `lookup` | lookup / generate |
| `style` | string | 否 | `colon` | colon / dash / dot / plain / lower |
| `input` | string | 否 | `00:0C:29:1A:2B:3C` | — |
| `locallyAdministered` | boolean | 否 | false | — |
| `multicast` | boolean | 否 | false | — |
| `count` | integer | 否 | 5 | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `list` | string[] | MAC 地址 |
| `info` | object<string, string> | 地址信息 |

**示例请求**

```http
GET /api/v1/network/mac-address-lookup?mode=lookup&input=00%3A0C%3A29%3A1A%3A2B%3A3C
```


<!-- ======== -->

### 端口查询 `GET /api/v1/network/port-lookup`

常见端口用途查询，支持按端口号、服务名或关键词搜索

> 后端持有完整 IANA 端口注册表

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `keyword` | string | 否 | 空字符串 | — |
| `range` | string | 否 | `all` | all / well / registered / dynamic |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `table` | object[] | 端口列表（列：`port`, `protocol`, `service`, `category`, `description`） |
| `stats` | string | 统计 |

**示例请求**

```http
GET /api/v1/network/port-lookup?keyword=443
```


<!-- ======== -->

### SSL 证书检查 `GET /api/v1/network/ssl-cert-check`

检查站点 HTTPS 可达性；证书颁发者、有效期等明细由后端读取

> 后端使用 OpenSSL 读取证书链、SAN、有效期与协议版本

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `url` | string | 是 | `https://www.mozilla.org` | — |
| `timeout` | integer | 否 | 5000 | — |
| `probe` | boolean | 否 | true | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `summary` | object<string, string> | 检查概要 |
| `checklist` | object[] | 检查项（列：`item`, `result`, `note`） |
| `note` | string | 说明 |

**示例请求**

```http
GET /api/v1/network/ssl-cert-check
```


<!-- ======== -->

### 个人所得税计算 `POST /api/v1/calc/tax-calculator`

工资薪金个税、年终奖计税与到手收入测算

> 税率表由后端配置，便于政策调整

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `salary` | number | 是 | 20000 | — |
| `insurance` | number | 否 | 2000 | — |
| `special` | number | 否 | 2000 | 子女教育、房贷利息、赡养老人等合计 |
| `bonus` | number | 否 | 0 | — |
| `bonusSeparate` | boolean | 否 | true | — |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `summary` | object<string, string> | 计算结果 |
| `bonusDetail` | object<string, string> | 年终奖计税 |
| `brackets` | object[] | 税率表（列：`range`, `monthly`, `rate`, `deduction`） |

**示例请求**

```http
POST /api/v1/calc/tax-calculator
Content-Type: application/json

{
  "salary": 20000,
  "insurance": 2000,
  "special": 2000,
  "bonus": 0
}
```


<!-- ======== -->

### 货币汇率换算 `GET /api/v1/calc/currency-converter`

常见货币兑换换算（内置参考汇率，实时汇率由后端提供）

> 后端对接实时汇率源（如 exchangerate.host）并缓存，返回 rate 与 updatedAt

**请求参数**

| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
| --- | --- | --- | --- | --- |
| `amount` | number | 是 | 100 | — |
| `from` | string | 否 | `USD` | CNY / USD / EUR / GBP / JPY / HKD / MOP / TWD / KRW / SGD / AUD / NZD / CAD / CHF / THB / MYR / IDR / PHP / VND / INR / RUB / AED / SAR / TRY / ZAR / BRL / MXN / SEK / NOK / DKK / PLN / XAU |
| `to` | string | 否 | `CNY` | CNY / USD / EUR / GBP / JPY / HKD / MOP / TWD / KRW / SGD / AUD / NZD / CAD / CHF / THB / MYR / IDR / PHP / VND / INR / RUB / AED / SAR / TRY / ZAR / BRL / MXN / SEK / NOK / DKK / PLN / XAU |

**响应 data**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `result` | string | 换算结果 |
| `info` | object<string, string> | 汇率详情 |
| `table` | object[] | 全部币种对照（列：`code`, `name`, `symbol`, `amount`） |

**示例请求**

```http
GET /api/v1/calc/currency-converter?amount=100&from=USD&to=CNY
```


<!-- ======== -->
