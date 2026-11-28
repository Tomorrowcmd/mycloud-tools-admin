# Qoder 会话导出：查看工作区项目

- 会话 ID：`a84482f2-18dd-4031-b5cb-e116d8866667`
- 标题：查看工作区项目
- 工作目录：`D:\code\mycloud-tools-admin`
- 模型：qmodel_38max　权限模式：auto
- 创建：2026-11-21 18:23:49　最后更新：2026-11-21 18:38:12
- 消息数：10

> 由 Qoder 本地数据库 main.sqlite 只读导出；hook/thinking 类噪点已省略，工具返回超过 600 字符已截断。

---

## 第 1 轮 · 用户　`2026-11-21 18:23:49`

你能看到工作区的mycloud-tools-web项目吗

### 助手　`status=completed`　耗时 33s　回合 4

我看一下工作区里有哪些项目目录。

**🔧 Bash**  `status=completed`
- `command`: ls -la "D:/code" 2>/dev/null | head -50
- `description`: 列出 D:/code 下的目录

```
total 56
drwxr-xr-x 1 zwt98 197609 0 Nov 15 10:34 .
drwxr-xr-x 1 zwt98 197609 0 Nov 21 11:22 ..
drwxr-xr-x 1 zwt98 197609 0 Apr 29  2026 Data-Analysis
drwxr-xr-x 1 zwt98 197609 0 Apr 29  2026 DataStructures
drwxr-xr-x 1 zwt98 197609 0 Apr 29  2026 DesignPattern
drwxr-xr-x 1 zwt98 197609 0 Nov  2 11:51 Go-project
drwxr-xr-x 1 zwt98 197609 0 Oct 26 15:36 PythonProject
drwxr-xr-x 1 zwt98 197609 0 May 27 18:48 SQL
drwxr-xr-x 1 zwt98 197609 0 Oct 26 09:52 WelcomeScreen
drwxr-xr-x 1 zwt98 197609 0 Aug 18 22:43 aircraft-battle
drwxr-xr-x 1 zwt98 197609 0 Nov  2 21:21 go-practice-annotated
drwxr-xr-x 
…（已截断，原长 1376 字符）
```

**🔧 Bash**  `status=completed`
- `command`: ls -la "D:/code/mycloud-tools-admin" 2>/dev/null | head -50
- `description`: 列出当前工作目录内容

```
total 20
drwxr-xr-x 1 zwt98 197609    0 Nov 21 16:31 .
drwxr-xr-x 1 zwt98 197609    0 Nov 15 10:34 ..
drwxr-xr-x 1 zwt98 197609    0 Nov 21 16:24 .idea
-rw-r--r-- 1 zwt98 197609 1535 Nov 15 17:45 go.mod
-rw-r--r-- 1 zwt98 197609 7860 Nov 15 17:45 go.sum
-rw-r--r-- 1 zwt98 197609  116 Nov 20 20:12 main.go
```

**🔧 Bash**  `status=completed`
- `command`: ls -la "D:/code/mycloud-tools-web" 2>/dev/null | head -40
- `description`: 列出 mycloud-tools-web 目录内容

```
total 245
drwxr-xr-x 1 zwt98 197609      0 Nov 21 17:19 .
drwxr-xr-x 1 zwt98 197609      0 Nov 15 10:34 ..
-rw-r--r-- 1 zwt98 197609    411 Nov 21 17:19 .env
-rw-r--r-- 1 zwt98 197609    396 Oct  9 20:43 .gitignore
drwxr-xr-x 1 zwt98 197609      0 Nov 15 00:13 .vscode
-rw-r--r-- 1 zwt98 197609   1378 Nov 15 00:13 README.md
drwxr-xr-x 1 zwt98 197609      0 Nov 21 17:29 dist
drwxr-xr-x 1 zwt98 197609      0 Nov 21 17:16 docs
-rw-r--r-- 1 zwt98 197609    506 Nov 15 00:35 env.d.ts
-rw-r--r-- 1 zwt98 197609    923 Nov 15 00:34 index.html
drwxr-xr-x 1 zwt98 197609      0 Nov 15 00:56 node_modules
-r
…（已截断，原长 1127 字符）
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-web/package.json
- `pattern`: "name"
- `head_limit`: 10
- `output_mode`: content

```
2:  "name": "mycloud-tools-web",
```

能看到，但它不在当前工作区内。

- 当前工作区根目录是 [D:\code\mycloud-tools-admin](file:///D:/code/mycloud-tools-admin)，里面只有一个很小的 Go 项目（[go.mod](file:///D:/code/mycloud-tools-admin/go.mod)、[main.go](file:///D:/code/mycloud-tools-admin/main.go)）。
- `mycloud-tools-web` 是同级目录 [D:\code\mycloud-tools-web](file:///D:/code/mycloud-tools-web)，是一个 Vue + Vite + TypeScript 项目（含 `src`、`dist`、`docs`、`scripts`、`vite.config.ts` 等）。

我可以用绝对路径读取和搜索它的文件，但它没有被索引为工作区，所以跨文件的语义检索、项目知识库这类能力对它不生效。如果要深入改这个项目，建议把 `mycloud-tools-web`（或 `D:\code`）作为工作区打开。需要我现在基于绝对路径去看它的哪部分内容？


---

## 第 2 轮 · 用户　`2026-11-21 18:25:09`

那个是我的前端项目，这个工作区是用来实现对应的后端go接口的

### 助手　`status=interrupted`　耗时 119s　回合 7

> ⚠️ 该回复被中断，未执行完。

明白了，那我先摸清两边的现状：当前 Go 项目里已有什么，以及前端定义了哪些接口。

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/main.go

```
1	package main
2	
3	import (
4		"github.com/gin-gonic/gin"
5	)
6	
7	
8	func main() {
9		route := gin.Default()
10	
11		route.Run(":8080")
12	}
13	
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/go.mod

```
1	module mycloud-tools-admin
2	
3	go 1.27
4	
5	require github.com/gin-gonic/gin v1.12.0
6	
7	require (
8		github.com/bytedance/gopkg v0.1.3 // indirect
9		github.com/bytedance/sonic v1.15.0 // indirect
10		github.com/bytedance/sonic/loader v0.5.0 // indirect
11		github.com/cloudwego/base64x v0.1.6 // indirect
12		github.com/gabriel-vasile/mimetype v1.4.12 // indirect
13		github.com/gin-contrib/sse v1.1.0 // indirect
14		github.com/go-playground/locales v0.14.1 // indirect
15		github.com/go-playground/universal-translator v0.18.1 // indirect
16		github.com/go-playground/validator/v10 v10.30.1 /
…（已截断，原长 1640 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/package.json

```
1	{
2	  "name": "mycloud-tools-web",
3	  "version": "0.0.0",
4	  "private": true,
5	  "type": "module",
6	  "scripts": {
7	    "dev": "vite",
8	    "build": "run-p type-check \"build-only {@}\" --",
9	    "preview": "vite preview",
10	    "build-only": "vite build",
11	    "type-check": "vue-tsc --build"
12	  },
13	  "dependencies": {
14	    "@element-plus/icons-vue": "^2.3.2",
15	    "@tailwindcss/vite": "^4.3.5",
16	    "axios": "^1.21.1",
17	    "bcryptjs": "^3.0.3",
18	    "cronstrue": "^3.39.0",
19	    "crypto-js": "^4.1.1",
20	    "dayjs": "^1.11.23",
21	    "diff": "^9.0.0",
22	    "ele
…（已截断，原长 1604 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/.env

```
1	# 后端 Go(Gin) 服务地址前缀，开发环境由 vite proxy 转发到 http://127.0.0.1:9020
2	VITE_API_BASE_URL=/api
3	
4	# false = 全部工具使用浏览器本地实现（开箱可用，无需后端）
5	# true  = 全部工具通过 axios 请求后端接口
6	VITE_USE_BACKEND=false
7	
8	# 后端请求失败时自动回退到本地实现，保证页面始终可用
9	VITE_BACKEND_FALLBACK=true
10	
11	VITE_API_TIMEOUT=20000
12	
```

前端 `.env` 里写着后端是 Gin 服务、端口 9020、前缀 `/api`。我去看前端的接口层定义。

**🔧 Bash**  `status=completed`
- `command`: find "D:/code/mycloud-tools-web/src" -type f \( -name "*.ts" -o -name "*.vue" \) | head -80; echo "---count---"; find "D:/code/mycloud-tools-web/src" -type f | wc -l
- `description`: 列出前端 src 下的文件

```
D:/code/mycloud-tools-web/src/api/http.ts
D:/code/mycloud-tools-web/src/api/invoke.ts
D:/code/mycloud-tools-web/src/App.vue
D:/code/mycloud-tools-web/src/components/layout/AppHeader.vue
D:/code/mycloud-tools-web/src/components/layout/AppLayout.vue
D:/code/mycloud-tools-web/src/components/layout/AppSidebar.vue
D:/code/mycloud-tools-web/src/components/tool/ApiDialog.vue
D:/code/mycloud-tools-web/src/components/tool/FieldRenderer.vue
D:/code/mycloud-tools-web/src/components/tool/ResultRenderer.vue
D:/code/mycloud-tools-web/src/components/tool/ToolPage.vue
D:/code/mycloud-tools-web/src/components/
…（已截断，原长 2423 字符）
```

**🔧 Bash**  `status=completed`
- `command`: ls -la "D:/code/mycloud-tools-web/docs" "D:/code/mycloud-tools-web/scripts" 2>/dev/null
- `description`: 列出 docs 和 scripts 目录

```
D:/code/mycloud-tools-web/docs:
total 256
drwxr-xr-x 1 zwt98 197609      0 Nov 21 17:16 .
drwxr-xr-x 1 zwt98 197609      0 Nov 21 17:19 ..
-rw-r--r-- 1 zwt98 197609 114339 Nov 21 17:19 API接口文档.md
-rw-r--r-- 1 zwt98 197609 133239 Nov 21 17:19 功能说明书.md
-rw-r--r-- 1 zwt98 197609   7436 Nov 21 17:16 后端接口调用建议.md

D:/code/mycloud-tools-web/scripts:
total 24
drwxr-xr-x 1 zwt98 197609     0 Nov 21 17:19 .
drwxr-xr-x 1 zwt98 197609     0 Nov 21 17:19 ..
-rw-r--r-- 1 zwt98 197609 18798 Nov 21 17:19 gen-docs.mjs
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/docs/后端接口调用建议.md

```
1	# 后端接口调用建议清单
2	
3	> 适用工程：mycloud-tools-web（Vue 3 + Vite）／后续 Go（Gin + SQLite）后端
4	> 维护方式：手工维护。本文与《API 接口文档》配套使用——接口路径、入参出参以《API 接口文档》为准，本文只回答"哪些接口值得/必须实现"。
5	
6	## 1. 结论速览
7	
8	前端所有工具默认在浏览器本地计算（`tool.run`），开启"调用后端接口"后按注册表声明的 `api.method + api.path` 请求 Gin（统一入口见 `src/api/invoke.ts` 的 `runTool()`），失败可自动回退本地。按"本地能力"把 131 个工具对应的接口分成四档：
9	
10	| 档位 | 含义 | 数量 | 后端实现优先级 |
11	|---|---|---|---|
12	| A 必须后端 | 浏览器物理上做不到，本地模式核心输出缺失或只是占位 | 4 | P0，先做 |
13	| B 强烈建议后端 | 本地可用但数据静态/不全/近似，后端显著提升准确性与完整性 | 9 | P1 |
14	| C 可选增强 | 本地已完整，后端仅提供附加价值（校时、全量检索、统计） | 3 | P2 |
15	| D 纯本地即可 | 计算/加解密/格式化类，建议永久保持本地 | 115 | 可不实
…（已截断，原长 4387 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/api/invoke.ts

```
1	import { http, unwrap, API_VERSION } from './http'
2	import type { ApiResponse, FormValues, ResultValues, ToolDefinition } from '@/core/types'
3	import { useAppStore } from '@/stores/app'
4	
5	export type RunSource = 'local' | 'backend'
6	
7	export interface RunOutcome {
8	  values: ResultValues
9	  source: RunSource
10	  /** 后端失败后回退到本地实现时给出的提示 */
11	  warning?: string
12	}
13	
14	/**
15	 * 工具执行的唯一入口。
16	 *
17	 * - 关闭后端模式（默认）：直接调用 tool.run 的浏览器本地实现，无需启动 Go 服务即可使用。
18	 * - 开启后端模式：按 tool.api 声明的方法与路径请求 Gin 接口，请求体即 FormValues。
19	 * - 后端不可用且允许回退时，自动降级到本地实现并在界面上给出提示。
20	 *
21	 * 因为两种模式的入参、出参结构完全
…（已截断，原长 2353 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/api/http.ts

```
1	import axios, { type AxiosInstance } from 'axios'
2	import { ElMessage } from 'element-plus'
3	import type { ApiResponse } from '@/core/types'
4	
5	/** 所有后端接口的统一版本前缀 */
6	export const API_VERSION = '/v1'
7	
8	export const http: AxiosInstance = axios.create({
9	  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
10	  timeout: Number(import.meta.env.VITE_API_TIMEOUT || 20000),
11	  headers: { 'Content-Type': 'application/json;charset=UTF-8' },
12	})
13	
14	http.interceptors.request.use((config) => {
15	  config.headers.set('X-Client', 'cloudtools-web')
16	  return config
17	})
18	
19	http.
…（已截断，原长 1401 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/vite.config.ts

```
1	import { fileURLToPath, URL } from 'node:url'
2	
3	import { defineConfig } from 'vite'
4	import vue from '@vitejs/plugin-vue'
5	import vueDevTools from 'vite-plugin-vue-devtools'
6	import tailwindcss from '@tailwindcss/vite'
7	
8	// https://vite.dev/config/
9	export default defineConfig({
10	  plugins: [vue(), vueDevTools(), tailwindcss()],
11	  resolve: {
12	    alias: {
13	      '@': fileURLToPath(new URL('./src', import.meta.url)),
14	    },
15	  },
16	  server: {
17	    port: 5173,
18	    // 后端 Go(Gin) 工程监听 9020，前端所有 /api 请求代理过去
19	    proxy: {
20	      '/api': {
21	        target: 'http
…（已截断，原长 748 字符）
```

**🔧 Bash**  `status=completed`
- `command`: grep -n "^#\{1,3\} " "D:/code/mycloud-tools-web/docs/API接口文档.md" | head -60
- `description`: 提取 API 文档的标题结构

```
1:# 云工具集 API 接口文档（Go / Gin + SQLite 后端实现依据）
5:## 1. 全局约定
15:### 1.1 统一响应包装
29:### 1.2 错误码建议
40:### 1.3 请求参数与响应字段命名
46:## 2. 接口清单
182:## 3. 数字转换（number）
184:### 数字转中文大写金额 `POST /api/v1/number/amount-to-cn-uppercase`
217:### 中文大写金额转数字 `POST /api/v1/number/cn-uppercase-to-amount`
246:### 数字转人民币大写 `POST /api/v1/number/amount-to-rmb-bill`
278:### 数字转英文金额 `POST /api/v1/number/amount-to-english`
310:### 进制转换 `POST /api/v1/number/radix-convert`
346:### 整数与罗马数字互转 `POST /api/v1/number/roman-numeral`
376:### 数字转中文 `POST /api/v1/number/number-to-chinese`
406:### 数字转繁体中文 `POST /api/v1/number/number-to-trad
…（已截断，原长 2874 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/docs/API接口文档.md
- `limit`: 182

```
1	# 云工具集 API 接口文档（Go / Gin + SQLite 后端实现依据）
2	
3	> 版本：v1.0　生成日期：2026-11-21　接口总数：131
4	
5	## 1. 全局约定
6	
7	| 项 | 约定 |
8	| --- | --- |
9	| Base URL | 前端 `VITE_API_BASE_URL`，默认 `/api`（Vite 开发代理到 `http://127.0.0.1:9020`） |
10	| 版本前缀 | `/v1`，完整路径 = `/api` + `/v1` + 接口 path |
11	| Content-Type | POST 请求为 `application/json; charset=utf-8`；GET 请求参数走 query string |
12	| 字符编码 | UTF-8 |
13	| 时间格式 | 日期 `YYYY-MM-DD`，日期时间 `YYYY-MM-DD HH:mm:ss`，时间戳默认秒 |
14	
15	### 1.1 统一响应包装
16	
17	```json
18	{
19	  "code": 0,
20	  "message": "ok",
21	  "data": { }
22	}
23	```
24	
25	- `code = 0` 表示成功；非 0 表示业务错误，前端会把 `message
…（已截断，原长 10358 字符）
```

摸清楚了，两边的对接契约已经很明确：

**前端侧（mycloud-tools-web）**
- 统一入口 [src/api/invoke.ts:23](file:///D:/code/mycloud-tools-web/src/api/invoke.ts#L23)：`baseURL=/api` + 版本前缀 `/v1` + 注册表里的 `api.path`，GET 传 query、POST 传 JSON body，失败自动回退本地实现。
- [vite.config.ts:19](file:///D:/code/mycloud-tools-web/vite.config.ts#L19)：`/api` 代理到 `http://127.0.0.1:9020`，**没有 rewrite**，所以 Gin 的路由必须是 `/api/v1/...` 完整路径。
- [docs/API接口文档.md](file:///D:/code/mycloud-tools-web/docs/API接口文档.md) 已定义全部 **131 个接口**的入参/出参，响应统一信封 `{code,message,data}`，错误码 40001/40002/40003/50001/50002，另需 `GET /api/v1/health`。
- [docs/后端接口调用建议.md](file:///D:/code/mycloud-tools-web/docs/后端接口调用建议.md) 已按价值分档：**P0 = 4 个网络接口**（ssl-cert-check、ping-test、http-header-lookup、mac-address-lookup），P1 = 9 个，P2 = 3 个 + 使用统计，剩下 115 个纯计算类建议永久留本地。

**后端侧（当前工作区）**
- 只有一个 [main.go](file:///D:/code/mycloud-tools-admin/main.go)，`gin.Default()` 跑在 **:8080**，跟前端期望的 9020 对不上；go.mod 里还挂着一个没用的 `mongo-driver` 间接依赖。

也就是说骨架、端口、路由前缀、统一响应都还没落地。开工前有两个选择要你定。

**🔧 AskUserQuestionAsync**  `status=completed`
- `questions`: [{"header": "实现范围", "options": [{"description": "先建好项目分层（router/handler/service/统一响应/错误码/配置/中间件），监听 9020，实现 /api/v1/health 和 4 个浏览器做不到的网络接口：ssl-cert-check、ping-test、http-header-lookup、mac-address-lookup。收益最直接，能立刻联调。", "label": "骨架 + health + P0 四个接口（推荐）"}, {"description": "在骨架之上把文档里所有「必须/强烈建议/可选增强」的
…（已截断，原长 1176 字符）

```
Questions published. No user answer has been received. Replies will arrive as new user messages.
```


---

## 第 3 轮 · 用户　`2026-11-21 18:38:12`

- 📎 附件：`API接口文档.md` → `D:\code\mycloud-tools-web\docs\API接口文档.md`（114339 bytes）
- 📎 附件：`功能说明书.md` → `D:\code\mycloud-tools-web\docs\功能说明书.md`（133239 bytes）
- 📎 附件：`后端接口调用建议.md` → `D:\code\mycloud-tools-web\docs\后端接口调用建议.md`（7436 bytes）
这个工作区是用来实现对应的后端go接口的，只创建了一个空壳，我需要你根据我的那个前端工作区的接口文档完成后端的项目，主要用gin框架，数据库用sqlite轻量一点的保存需要持久化的数据，我把需求文档再发给你看看，你也可以去前端工作区查看主要完成端口接口那部份，里面主要是需要调用实现后端接口的api，现在开始吧，有需要向我确认的可以和我说


### 助手　`status=interrupted`　耗时 3225s　回合 135

> ⚠️ 该回复被中断，未执行完。

收到。我按你文档里的分档来做：先搭好完整的 Gin + SQLite 工程骨架，再实现真正需要后端的那 16 个接口（A/B/C 档）+ `/health` + 使用统计；115 个纯计算类按你文档建议先不做，留好位置后续增量补。

先把这 16 个接口的精确契约抠出来。

**🔧 Bash**  `status=completed`
- `command`: cd "D:/code/mycloud-tools-web/docs" && grep -n "^### " API接口文档.md | grep -Ei "ip-lookup|ipv6-lookup|dns-lookup|whois-lookup|ping-test|http-header-lookup|mac-address-lookup|port-lookup|ssl-cert-check|currency-converter|tax-calculator|holiday-lookup|current-timestamp|http-status-lookup|mime-lookup|rsa-keygen|domain-resolve|user-agent-parse"
- `description`: 定位目标接口在文档中的行号

```
1315:### HTTP 状态码查询 `GET /api/v1/codec/http-status-lookup`
1339:### MIME 类型查询 `GET /api/v1/codec/mime-lookup`
2440:### 当前时间戳 `GET /api/v1/datetime/current-timestamp`
2768:### 节假日查询 `GET /api/v1/datetime/holiday-lookup`
3110:### RSA 密钥生成 `POST /api/v1/crypto/rsa-keygen`
3271:### IP 地址查询 `GET /api/v1/network/ip-lookup`
3329:### IPv6 查询 `GET /api/v1/network/ipv6-lookup`
3356:### DNS 查询 `GET /api/v1/network/dns-lookup`
3383:### 域名解析查询 `GET /api/v1/network/domain-resolve`
3409:### Whois 查询 `GET /api/v1/network/whois-lookup`
3436:### Ping 测试 `POST /api/v1/network/ping-test`
3468:### HTTP Header 查询 `
…（已截断，原长 1022 字符）
```

**🔧 Bash**  `status=completed`
- `command`: cd "D:/code/mycloud-tools-admin" && go version && go env GOPATH GOMODCACHE GOFLAGS GOPROXY
- `description`: 检查 Go 环境

```
go version go1.27.3 windows/amd64
C:\Users\zwt98\go
C:\Users\zwt98\go\pkg\mod

https://goproxy.cn,direct
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/docs/API接口文档.md
- `limit`: 400
- `offset`: 3271

```
3271	### IP 地址查询 `GET /api/v1/network/ip-lookup`
3272	
3273	IP 基础信息：类型、分类、进制表示，可选联网查询归属地
3274	
3275	> 后端返回归属地、ASN 与运营商信息
3276	
3277	**请求参数**
3278	
3279	| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
3280	| --- | --- | --- | --- | --- |
3281	| `ip` | string | 是 | `192.168.1.100` | — |
3282	| `remote` | boolean | 否 | true | — |
3283	| `self` | boolean | 否 | false | — |
3284	
3285	**响应 data**
3286	
3287	| 字段 | 类型 | 说明 |
3288	| --- | --- | --- |
3289	| `address` | string | IP |
3290	| `info` | object<string, string> | 本地分析 |
3291	| `geo` | object<string, string> | 归属地信息 |
3292	
3293	**示例请求**
3294	
3295	```http
…（已截断，原长 10117 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/core/types.ts

```
1	import type { Component } from 'vue'
2	
3	/** 工具分类 ID，与后端 API 的路径前缀一一对应 */
4	export type CategoryId =
5	  | 'number'
6	  | 'random'
7	  | 'codec'
8	  | 'text'
9	  | 'datetime'
10	  | 'crypto'
11	  | 'network'
12	  | 'calc'
13	
14	export interface CategoryMeta {
15	  id: CategoryId
16	  /** 中文分类名 */
17	  name: string
18	  /** Element Plus 图标组件名，见 src/core/icons.ts */
19	  icon: string
20	  /** 分类简介，展示在首页卡片上 */
21	  description: string
22	  /** 主题色（Tailwind 任意值或十六进制），用于首页卡片点缀 */
23	  accent: string
24	  order: number
25	}
26	
27	/** 表单字段原始值类型 */
28	export type FieldValue =
29	  | string
30	  |
…（已截断，原长 4900 字符）
```

**🔧 Bash**  `status=completed`
- `command`: cd "D:/code/mycloud-tools-web/src" && wc -l tools/network/index.ts tools/network/lib.ts tools/datetime/index.ts tools/datetime/lib.ts tools/calc/index.ts tools/calc/lib.ts tools/codec/index.ts tools/codec/format.ts tools/crypto/index.ts core/registry.ts stores/app.ts
- `description`: 统计前端工具实现文件行数

```
   918 tools/network/index.ts
   478 tools/network/lib.ts
   940 tools/datetime/index.ts
   269 tools/datetime/lib.ts
  1176 tools/calc/index.ts
   542 tools/calc/lib.ts
     5 tools/codec/index.ts
  1000 tools/codec/format.ts
  1226 tools/crypto/index.ts
   222 core/registry.ts
    55 stores/app.ts
  6831 total

Shell cwd was reset to D:\code\mycloud-tools-admin
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/docs/API接口文档.md
- `limit`: 50
- `offset`: 1315

```
1315	### HTTP 状态码查询 `GET /api/v1/codec/http-status-lookup`
1316	
1317	查询 HTTP 状态码含义，支持按码值或关键词过滤
1318	
1319	> keyword 为空时返回全部状态码
1320	
1321	**请求参数**
1322	
1323	| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
1324	| --- | --- | --- | --- | --- |
1325	| `keyword` | string | 否 | 空字符串 | — |
1326	
1327	**响应 data**
1328	
1329	| 字段 | 类型 | 说明 |
1330	| --- | --- | --- |
1331	| `table` | object[] | 状态码（列：`code`, `phrase`, `chinese`, `category`, `detail`） |
1332	
1333	**示例请求**
1334	
1335	```http
1336	GET /api/v1/codec/http-status-lookup?keyword=404
1337	```
1338	
1339	### MIME 类型查询 `GET /api/v1/codec/mime-lookup`
1340	
…（已截断，原长 1101 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/docs/API接口文档.md
- `limit`: 36
- `offset`: 2440

```
2440	### 当前时间戳 `GET /api/v1/datetime/current-timestamp`
2441	
2442	实时显示当前 Unix 时间戳与各种时间表示形式
2443	
2444	> 返回服务器时间与本地时间差异，便于校时
2445	
2446	**请求参数**
2447	
2448	| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
2449	| --- | --- | --- | --- | --- |
2450	
2451	**响应 data**
2452	
2453	| 字段 | 类型 | 说明 |
2454	| --- | --- | --- |
2455	
2456	### 时间格式转换 `POST /api/v1/datetime/time-format-convert`
2457	
2458	多种日期格式互转，一次输出全部常见格式
2459	
2460	**请求参数**
2461	
2462	| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
2463	| --- | --- | --- | --- | --- |
2464	| `input` | string | 是 | `2026-11-15 09:30:00` | — |
2465	| `sourceFormat` | string | 否 | `au
…（已截断，原长 1759 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/docs/API接口文档.md
- `limit`: 45
- `offset`: 2768

```
2768	### 节假日查询 `GET /api/v1/datetime/holiday-lookup`
2769	
2770	查询中国法定节假日与调休安排，判断某天是否放假
2771	
2772	> year 为空时返回当年；后端可由 SQLite 提供权威放假安排
2773	
2774	**请求参数**
2775	
2776	| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
2777	| --- | --- | --- | --- | --- |
2778	| `year` | integer | 否 | 2026 | — |
2779	| `keyword` | string | 否 | 空字符串 | — |
2780	| `onlyStatutory` | boolean | 否 | false | — |
2781	
2782	**响应 data**
2783	
2784	| 字段 | 类型 | 说明 |
2785	| --- | --- | --- |
2786	| `table` | object[] | 节假日安排（列：`date`, `weekday`, `name`, `type`, `distance`） |
2787	| `summary` | object<string, string> | 统计 |
2788	
2789	**示例请求*
…（已截断，原长 1171 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/docs/API接口文档.md
- `limit`: 45
- `offset`: 3110

```
3110	### RSA 密钥生成 `POST /api/v1/crypto/rsa-keygen`
3111	
3112	生成 RSA 公钥/私钥（PEM 与 JWK），支持加密与签名两种用途
3113	
3114	> 生产环境建议由后端生成并安全存储私钥
3115	
3116	**请求参数**
3117	
3118	| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
3119	| --- | --- | --- | --- | --- |
3120	| `modulusLength` | integer | 否 | 2048 | — |
3121	| `usage` | string | 否 | `encrypt` | encrypt / sign |
3122	| `hash` | string | 否 | `SHA-256` | SHA-256 / SHA-384 / SHA-512 |
3123	
3124	**响应 data**
3125	
3126	| 字段 | 类型 | 说明 |
3127	| --- | --- | --- |
3128	| `publicKey` | string | 公钥（PEM） |
3129	| `privateKey` | string | 私钥（PEM） |
3130	| `jwk` | string | 公钥 JWK 
…（已截断，原长 1135 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/docs/API接口文档.md
- `limit`: 60
- `offset`: 3812

```
3812	### 个人所得税计算 `POST /api/v1/calc/tax-calculator`
3813	
3814	工资薪金个税、年终奖计税与到手收入测算
3815	
3816	> 税率表由后端配置，便于政策调整
3817	
3818	**请求参数**
3819	
3820	| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
3821	| --- | --- | --- | --- | --- |
3822	| `salary` | number | 是 | 20000 | — |
3823	| `insurance` | number | 否 | 2000 | — |
3824	| `special` | number | 否 | 2000 | 子女教育、房贷利息、赡养老人等合计 |
3825	| `bonus` | number | 否 | 0 | — |
3826	| `bonusSeparate` | boolean | 否 | true | — |
3827	
3828	**响应 data**
3829	
3830	| 字段 | 类型 | 说明 |
3831	| --- | --- | --- |
3832	| `summary` | object<string, string> | 计算结果 |
3833	| `bonusDetail` | o
…（已截断，原长 1649 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/docs/API接口文档.md
- `limit`: 50
- `offset`: 3955

```
3955	### 货币汇率换算 `GET /api/v1/calc/currency-converter`
3956	
3957	常见货币兑换换算（内置参考汇率，实时汇率由后端提供）
3958	
3959	> 后端对接实时汇率源（如 exchangerate.host）并缓存，返回 rate 与 updatedAt
3960	
3961	**请求参数**
3962	
3963	| 参数 | 类型 | 必填 | 默认值 | 可选值 / 说明 |
3964	| --- | --- | --- | --- | --- |
3965	| `amount` | number | 是 | 100 | — |
3966	| `from` | string | 否 | `USD` | CNY / USD / EUR / GBP / JPY / HKD / MOP / TWD / KRW / SGD / AUD / NZD / CAD / CHF / THB / MYR / IDR / PHP / VND / INR / RUB / AED / SAR / TRY / ZAR / BRL / MXN / SEK / NOK / DKK / PLN / XAU |
3967	| `to` | string | 否 | `CNY` | CNY / USD / EUR / GBP / JPY / HKD 
…（已截断，原长 1870 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/network/index.ts

```
1	import type { ToolDefinition } from '@/core/types'
2	import { asBool, asInt, asString, asStringArray, clamp, requireString, round, ToolError } from '@/lib/common'
3	import {
4	  analyzeIpv4,
5	  analyzeSubnet,
6	  COMMON_PORTS,
7	  compressIpv6,
8	  dnsStatusName,
9	  dnsTypeCode,
10	  dnsTypeName,
11	  DNS_RECORD_TYPES,
12	  expandIpv6,
13	  external,
14	  formatMac,
15	  intToIpv4,
16	  ipv4ToInt,
17	  ipv6ReversePtr,
18	  ipv6Type,
19	  KNOWN_OUI,
20	  normalizeMac,
21	  parseDomain,
22	  parseUserAgent,
23	  resolveDoh,
24	  type DohAnswer,
25	} from './lib'
26	
27	const CATEGORY = '/net
…（已截断，原长 41564 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/network/lib.ts

```
1	import axios from 'axios'
2	import { ToolError } from '@/lib/common'
3	
4	/** 第三方公共服务（DoH、RDAP、IP 归属地）使用独立实例，不复用后端 /api 实例 */
5	export const external = axios.create({ timeout: 8000 })
6	
7	export interface Ipv4Info {
8	  parts: number[]
9	  text: string
10	  int: number
11	  hex: string
12	  binary: string
13	  octal: string
14	  className: string
15	  isPrivate: boolean
16	  isLoopback: boolean
17	  isMulticast: boolean
18	  isLinkLocal: boolean
19	  isReserved: boolean
20	  isBroadcast: boolean
21	  scope: string
22	}
23	
24	export function parseIpv4(input: string): number[] {
25	  const t
…（已截断，原长 20418 字符）
```

现在取剩下几个工具的实现细节。

**🔧 Bash**  `status=completed`
- `command`: cd "D:/code/mycloud-tools-web/src/tools" && grep -n "id: 'current-timestamp'\|id: 'holiday-lookup'" datetime/index.ts; echo "--- calc ---"; grep -n "id: 'currency-converter'\|id: 'tax-calculator'" calc/index.ts; echo "--- codec ---"; ls codec/; grep -rn "id: 'http-status-lookup'\|id: 'mime-lookup'" codec/ ; echo "--- crypto ---"; grep -n "id: 'rsa-keygen'" crypto/index.ts
- `description`: 定位剩余工具定义的行号

```
171:    id: 'current-timestamp',
863:    id: 'holiday-lookup',
--- calc ---
592:    id: 'tax-calculator',
994:    id: 'currency-converter',
--- codec ---
components
encoding.ts
format.ts
index.ts
codec/format.ts:673:    id: 'http-status-lookup',
codec/format.ts:724:    id: 'mime-lookup',
--- crypto ---
885:    id: 'rsa-keygen',

Shell cwd was reset to D:\code\mycloud-tools-admin
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/datetime/index.ts
- `limit`: 70
- `offset`: 165

```
165	        },
166	      }
167	    },
168	  },
169	
170	  {
171	    id: 'current-timestamp',
172	    name: '当前时间戳',
173	    category: 'datetime',
174	    description: '实时显示当前 Unix 时间戳与各种时间表示形式',
175	    keywords: ['当前时间', 'now', '实时', '时间戳'],
176	    kind: 'custom',
177	    component: CurrentTimestamp,
178	    api: { method: 'GET', path: `${CATEGORY}/current-timestamp`, note: '返回服务器时间与本地时间差异，便于校时' },
179	    fields: [],
180	    results: [],
181	    docs: '页面每秒刷新，全部在浏览器本地计算；后端接口可用于校正客户端与服务端的时间差。',
182	    run() {
183	      return { timestamp: String(Date.now()) }
184	    },
185	  },
186	
187	  
…（已截断，原长 3217 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/datetime/index.ts
- `limit`: 80
- `offset`: 860

```
860	  },
861	
862	  {
863	    id: 'holiday-lookup',
864	    name: '节假日查询',
865	    category: 'datetime',
866	    description: '查询中国法定节假日与调休安排，判断某天是否放假',
867	    keywords: ['节假日', '放假', '调休', 'holiday', '假期'],
868	    kind: 'lookup',
869	    api: { method: 'GET', path: `${CATEGORY}/holiday-lookup`, note: 'year 为空时返回当年；后端可由 SQLite 提供权威放假安排' },
870	    fields: [
871	      { key: 'year', label: '年份', kind: 'int', default: dayjs().year(), min: 2024, max: 2030 },
872	      { key: 'keyword', label: '关键词过滤', kind: 'text', default: '', placeholder: '如 春节 / 国庆', colSpan: 12 },
873	      { key: 'onlyStat
…（已截断，原长 3256 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/codec/format.ts
- `limit`: 120
- `offset`: 670

```
670	  },
671	
672	  {
673	    id: 'http-status-lookup',
674	    name: 'HTTP 状态码查询',
675	    category: 'codec',
676	    description: '查询 HTTP 状态码含义，支持按码值或关键词过滤',
677	    keywords: ['http', '状态码', 'status', '404', '500'],
678	    kind: 'lookup',
679	    api: { method: 'GET', path: `${CATEGORY}/http-status-lookup`, note: 'keyword 为空时返回全部状态码' },
680	    fields: [
681	      { key: 'keyword', label: '状态码或关键词', kind: 'text', default: '', placeholder: '例如 404 或 重定向', colSpan: 24 },
682	    ],
683	    results: [
684	      {
685	        key: 'table',
686	        label: '状态码',
687	        kind: 'table',

…（已截断，原长 4323 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/lib/common.ts

```
1	import type { FieldValue } from '@/core/types'
2	
3	/** run() 内部抛出的可读错误，界面会以红色提示展示 message */
4	export class ToolError extends Error {
5	  constructor(message: string) {
6	    super(message)
7	    this.name = 'ToolError'
8	  }
9	}
10	
11	export function asString(value: unknown, fallback = ''): string {
12	  if (value === null || value === undefined) return fallback
13	  if (typeof value === 'string') return value
14	  if (typeof value === 'number' || typeof value === 'boolean') return String(value)
15	  if (Array.isArray(value)) return value.map((item) => asString(item)).join(',')
16	  retur
…（已截断，原长 6480 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/calc/index.ts
- `limit`: 95
- `offset`: 590

```
590	
591	  {
592	    id: 'tax-calculator',
593	    name: '个人所得税计算',
594	    category: 'calc',
595	    description: '工资薪金个税、年终奖计税与到手收入测算',
596	    keywords: ['个税', '税', '工资', '年终奖', '五险一金', 'salary'],
597	    kind: 'transform',
598	    api: { method: 'POST', path: `${CATEGORY}/tax-calculator`, note: '税率表由后端配置，便于政策调整' },
599	    fields: [
600	      { key: 'salary', label: '税前月薪（元）', kind: 'number', default: 20000, min: 0, colSpan: 8, required: true },
601	      { key: 'insurance', label: '五险一金（元/月）', kind: 'number', default: 2000, min: 0, colSpan: 8 },
602	      { key: 'special', label: '专项附加扣除（
…（已截断，原长 5390 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/calc/index.ts
- `limit`: 75
- `offset`: 992

```
992	
993	  {
994	    id: 'currency-converter',
995	    name: '货币汇率换算',
996	    category: 'calc',
997	    description: '常见货币兑换换算（内置参考汇率，实时汇率由后端提供）',
998	    keywords: ['汇率', '货币', '美元', '人民币', '兑换', 'currency'],
999	    kind: 'transform',
1000	    api: { method: 'GET', path: `${CATEGORY}/currency-converter`, note: '后端对接实时汇率源（如 exchangerate.host）并缓存，返回 rate 与 updatedAt' },
1001	    fields: [
1002	      { key: 'amount', label: '金额', kind: 'number', default: 100, min: 0, colSpan: 8, required: true },
1003	      { key: 'from', label: '源币种', kind: 'select', default: 'USD', options: currencyOptions()
…（已截断，原长 3191 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/crypto/index.ts
- `limit`: 80
- `offset`: 883

```
883	
884	  {
885	    id: 'rsa-keygen',
886	    name: 'RSA 密钥生成',
887	    category: 'crypto',
888	    description: '生成 RSA 公钥/私钥（PEM 与 JWK），支持加密与签名两种用途',
889	    keywords: ['rsa', '密钥', '公钥', '私钥', 'pem', 'jwk', 'keygen'],
890	    kind: 'generator',
891	    api: { method: 'POST', path: `${CATEGORY}/rsa-keygen`, note: '生产环境建议由后端生成并安全存储私钥' },
892	    fields: [
893	      { key: 'modulusLength', label: '密钥长度', kind: 'int', default: 2048, min: 2048, max: 4096, step: 1024, colSpan: 12 },
894	      {
895	        key: 'usage',
896	        label: '用途',
897	        kind: 'radio',
898	        default: 'en
…（已截断，原长 3279 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/calc/index.ts
- `limit`: 30
- `offset`: 684

```
684	          年应纳税所得额: `${formatNumber(annualTaxable, 2)} 元`,
685	          年应缴个税: `${formatNumber(annual.tax, 2)} 元`,
686	          年到手收入: `${formatNumber(totalNet, 2)} 元`,
687	          综合税负率: `${round(((annual.tax + bonusTax) / Math.max(salary * 12 + bonus, 1)) * 100, 2)}%`,
688	        },
689	        bonusDetail: bonusInfo,
690	        brackets,
691	      }
692	    },
693	  },
694	
695	  {
696	    id: 'discount-calculator',
697	    name: '折扣计算',
698	    category: 'calc',
699	    description: '打折、直降、满减与叠加折扣后的实付金额',
700	    keywords: ['折扣', '打折', '满减', '优惠', '促销', '价格'],
701	    kind: 'trans
…（已截断，原长 1240 字符）
```

**🔧 Bash**  `status=completed`
- `command`: cd "D:/code/mycloud-tools-web/src/tools" && grep -n "CN_TAX_BRACKETS\|ANNUAL_BRACKETS\|bracketTax\|CURRENCY_RATES\|currencyOptions" calc/lib.ts calc/index.ts | head -30; echo "=== datetime/lib ==="; grep -n "CN_HOLIDAYS\|CN_WORKDAY_SWAP\|WEEKDAY_CN" datetime/lib.ts datetime/index.ts | head -20
- `description`: 定位税率表与汇率数据定义

```
calc/lib.ts:465:export const CURRENCY_RATES: Record<string, { name: string; symbol: string; cny: number }> = {
calc/lib.ts:500:export function currencyOptions(): { label: string; value: string }[] {
calc/lib.ts:501:  return Object.entries(CURRENCY_RATES).map(([code, item]) => ({ label: `${code} ${item.name}`, value: code }))
calc/lib.ts:505:export const CN_TAX_BRACKETS: { min: number; max: number; rate: number; deduction: number }[] = [
calc/lib.ts:516:export const CN_BONUS_BRACKETS = CN_TAX_BRACKETS
calc/lib.ts:519:  const bracket = CN_TAX_BRACKETS.find((item) => taxable > item.min && taxable
…（已截断，原长 3842 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/calc/lib.ts
- `limit`: 85
- `offset`: 460

```
460	      return ((celsius + 273.15) * 9) / 5
461	  }
462	}
463	
464	/** 静态参考汇率（1 单位外币 ≈ ? 人民币），仅用于离线估算；实时汇率由后端接口提供 */
465	export const CURRENCY_RATES: Record<string, { name: string; symbol: string; cny: number }> = {
466	  CNY: { name: '人民币', symbol: '¥', cny: 1 },
467	  USD: { name: '美元', symbol: '$', cny: 7.1 },
468	  EUR: { name: '欧元', symbol: '€', cny: 7.7 },
469	  GBP: { name: '英镑', symbol: '£', cny: 9.0 },
470	  JPY: { name: '日元', symbol: 'JP¥', cny: 0.047 },
471	  HKD: { name: '港币', symbol: 'HK$', cny: 0.91 },
472	  MOP: { name: '澳门元', symbol: 'MOP$', cny: 0.88 },
473	  TWD: { name: '新
…（已截断，原长 4035 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/calc/index.ts
- `limit`: 30
- `offset`: 50

```
50	  min: number
51	  max: number
52	  rate: number
53	  deduction: number
54	}
55	
56	/** 综合所得年度税率表（月起征点 5000 元 × 12） */
57	const ANNUAL_BRACKETS: Bracket[] = [
58	  { min: 0, max: 36000, rate: 0.03, deduction: 0 },
59	  { min: 36000, max: 144000, rate: 0.1, deduction: 2520 },
60	  { min: 144000, max: 300000, rate: 0.2, deduction: 16920 },
61	  { min: 300000, max: 420000, rate: 0.25, deduction: 31920 },
62	  { min: 420000, max: 660000, rate: 0.3, deduction: 52920 },
63	  { min: 660000, max: 960000, rate: 0.35, deduction: 85920 },
64	  { min: 960000, max: Number.POSITIVE_INFINITY, rate: 0.45, 
…（已截断，原长 1170 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/datetime/lib.ts
- `limit`: 110
- `offset`: 70

```
70	  { label: '（UTC-05:00）多伦多', value: 'America/Toronto' },
71	  { label: '（UTC-06:00）墨西哥城', value: 'America/Mexico_City' },
72	]
73	
74	/** 法定节假日（含调休放假日期），仅内置 2024—2027，其余年份由后端接口提供 */
75	export const CN_HOLIDAYS: Record<string, { date: string; name: string; statutory: boolean }[]> = {
76	  '2024': [
77	    { date: '2024-01-01', name: '元旦', statutory: true },
78	    { date: '2024-02-10', name: '春节', statutory: true },
79	    { date: '2024-02-11', name: '春节', statutory: false },
80	    { date: '2024-02-12', name: '春节', statutory: false },
81	    { date: '2024-02-13', name: '春节', statutory: fals
…（已截断，原长 6208 字符）
```

**🔧 Bash**  `status=completed`
- `command`: cd "D:/code/mycloud-tools-web/src/tools/codec" && grep -n "HTTP_STATUS\|MIME_TYPES\|categoryOfStatus" format.ts | head -20; echo "=== imports ==="; sed -n '1,40p' format.ts
- `description`: 查找状态码与 MIME 数据定义位置

```
33:const HTTP_STATUS: [number, string, string, string][] = [
95:const MIME_TYPES: [string, string, string][] = [
171:function categoryOfStatus(code: number): string {
704:      const rows = HTTP_STATUS.filter(([code, phrase, chinese, detail]) => {
716:        category: categoryOfStatus(code),
751:      const rows = MIME_TYPES.filter(([ext, mime, desc]) => {
=== imports ===
import type { ToolDefinition } from '@/core/types'
import { asBool, asInt, asString, clamp, requireString, round, ToolError } from '@/lib/common'
import { cronNextRuns, describeCronField, DOW_NAMES, MONTH_NAMES, parseCron } 
…（已截断，原长 1505 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/codec/format.ts
- `limit`: 150
- `offset`: 33

```
33	const HTTP_STATUS: [number, string, string, string][] = [
34	  [100, 'Continue', '继续', '请求已收到，请继续发送剩余部分'],
35	  [101, 'Switching Protocols', '切换协议', '服务器同意切换协议，如升级到 WebSocket'],
36	  [102, 'Processing', '处理中', '服务器已接受请求但尚未完成处理'],
37	  [103, 'Early Hints', '预提示', '在最终响应前返回预加载链接'],
38	  [200, 'OK', '请求成功', '最常见的成功响应'],
39	  [201, 'Created', '已创建', '请求成功并创建了新资源'],
40	  [202, 'Accepted', '已接受', '请求已接受但尚未处理完成（异步任务）'],
41	  [203, 'Non-Authoritative Information', '非授权信息', '返回的是第三方副本'],
42	  [204, 'No Content', '无内容', '成功但没有返回主体，常用于 DELETE'],
43	  [205, 'Reset Content', '重置内容', '要求客户端重置视图'],
44	  [
…（已截断，原长 7302 字符）
```

契约都拿到了，包括前端本地实现的精确输出结构。开始搭工程。

**🔧 Bash**  `status=completed`
- `command`: cd "D:/code/mycloud-tools-admin" && go get modernc.org/sqlite@latest 2>&1 | tail -5 && go get golang.org/x/net@latest 2>&1 | tail -5 && go get golang.org/x/crypto/bcrypt@latest 2>&1 | tail -3
- `description`: 引入 sqlite、x/net、bcrypt 依赖
- `timeout`: 300000

```
go: upgraded golang.org/x/sys v0.41.0 => v0.49.0
go: added modernc.org/libc v1.80.1
go: added modernc.org/mathutil v1.7.1
go: added modernc.org/memory v1.12.1
go: added modernc.org/sqlite v1.62.0
go: downloading golang.org/x/text v0.44.0
go: upgraded golang.org/x/crypto v0.48.0 => v0.59.0
go: upgraded golang.org/x/net v0.51.0 => v0.63.0
go: upgraded golang.org/x/sys v0.49.0 => v0.50.0
go: upgraded golang.org/x/text v0.34.0 => v0.44.0
```

依赖装好了。现在写基础设施层。

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/config/config.go
- `content`: package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 汇集全部运行期配置，均通过环境变量覆盖，未设置时使用默认值。
type Config struct {
	// Addr 监听地址。前端 vite 代理固定指向 127.0.0.1:9020，改动需同步修改 vite.config.ts。
	Addr string
	// GinMode 取值 debug / release / test。
	GinMode string
	// DBPath SQLite 文件路径，父目录不存在时自动创建。
	DBPath string
	// AllowOrigins CORS 允许的来源，"*" 表示放开。开发环境走 vite 代理属于同源，通常用不到。
	AllowOrigins []string
	/
…（已截断，原长 2715 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\config\config.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/num/num.go
- `content`: package num

import (
	"math"
	"strconv"
	"strings"
)

// Round 按小数位四舍五入，对齐前端 lib/common.ts 的 round()，
// 通过补偿 epsilon 规避 1.005 保留两位变成 1.00 的浮点陷阱。
func Round(value float64, digits int) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return value
	}
	factor := math.Pow(10, float64(digits))
	sign := 1.0
	if value < 0 {
		sign = -1.0
	}
	return math.Round((value+math.Nextafter(0, 1)*sign)
…（已截断，原长 1837 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\num\num.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/resp/resp.go
- `content`: package resp

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 业务错误码，与前端《API 接口文档》1.2 节保持一致。
const (
	CodeOK             = 0
	CodeMissingParam   = 40001
	CodeBadParam       = 40002
	CodeOutOfRange     = 40003
	CodeInternal       = 50001
	CodeUpstreamFailed = 50002
)

// Envelope 是全站统一响应包装，前端 unwrap() 依赖 code === 0 判断成功。
type Envelope struct {
	Code    int    `json:
…（已截断，原长 1978 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\resp\resp.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/resp/error.go
- `content`: package resp

import (
	"errors"
	"fmt"
	"net/http"
)

// Error 是面向用户的业务错误。Message 会被前端直接展示，必须是可读中文。
type Error struct {
	HTTPStatus int
	Code       int
	Message    string
	cause      error
}

func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.cause)
	}
	return e.Message
}

func (e *Error) Unwrap() error { return e.cause }

// MissingParam 参数缺失，对应 400
…（已截断，原长 1639 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\resp\error.go The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/num/num.go
- `old_string`: // Round 按小数位四舍五入，对齐前端 lib/common.ts 的 round()，
// 通过补偿 epsilon 规避 1.005 保留两位变成 1.00 的浮点陷阱。
func Round(value float64, digits int) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return value
	}
	factor := math.Pow(10, float64(digits))
	sign := 1.0
	if value < 0 {
		sign = -1.0
	}
	return math.Round((value+math.Nextafter(0, 1)*sign)*factor) / factor
}
- `new_string`: // jsEpsilon 取 JS 的 Number.EPSILON，保证与前端 round() 的补偿量一致。
const jsEpsilon = 2.220446049250313e-16

// Round 按小数位四舍五入，对齐前端 lib/common.ts 的 round()，
// 通过补偿 epsilon 规避 1.005 保留两位变成 1.00 的浮点陷阱。
func Round(value float64, digits int) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return value
	}
	factor := math.Pow(10, float64(digits))
	sign := 1.0
	if value < 0 {
		sign = -1.0
	}
	return m
…（已截断，原长 451 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\num\num.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/param/values.go
- `content`: package param

import (
	"encoding/json"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/resp"
)

// Values 是一次请求的全部入参。GET 走 query string（值都是字符串），
// POST 走 JSON body（值可能是数字/布尔/数组），统一收敛到这里再按需强转，
// 语义与前端 lib/common.ts 的 asString / asInt / asBool 完全一致，
// 这样同一个工具在本地模式和后端模式下拿到的结果不会有差异。
type Values map[string]any

// maxBodyBytes 限制请求体大小，避免超大 payload 打
…（已截断，原长 5685 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\param\values.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/netx/ipv4.go
- `content`: package netx

import (
	"fmt"
	"strconv"
	"strings"

	"mycloud-tools-admin/internal/resp"
)

// IPv4Info 是一次 IPv4 分析的全部结果，字段与前端 network/lib.ts 的 Ipv4Info 对应。
type IPv4Info struct {
	Parts       []int
	Text        string
	Int         uint32
	Hex         string
	Binary      string
	Octal       string
	ClassName   string
	IsPrivate   bool
	IsLoopback  bool
	IsMulticast bool
	IsLinkLocal bool
	IsReser
…（已截断，原长 5537 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\netx\ipv4.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/netx/ipv6.go
- `content`: package netx

import (
	"strconv"
	"strings"

	"mycloud-tools-admin/internal/resp"
)

// ExpandIPv6 把任意合法写法的 IPv6 展开成 8 组 4 位小写十六进制，
// 支持 :: 压缩、[] 包裹与 ::ffff:1.2.3.4 这类 IPv4 兼容写法。
func ExpandIPv6(input string) (string, error) {
	text := strings.TrimSpace(input)
	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		text = text[1 : len(text)-1]
	}
	if zone := strings.IndexByte(text, 
…（已截断，原长 4803 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\netx\ipv6.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/netx/mac.go
- `content`: package netx

import (
	"strings"

	"mycloud-tools-admin/internal/resp"
)

// MAC 输出格式，取值与前端 style 字段一致。
const (
	MACStyleColon = "colon"
	MACStyleDash  = "dash"
	MACStyleDot   = "dot"
	MACStylePlain = "plain"
	MACStyleLower = "lower"
)

// MACStyles 按前端下拉框顺序排列，用于「全部格式」输出。
var MACStyles = []struct {
	Value string
	Name  string
}{
	{MACStyleColon, "冒号分隔"},
	{MACStyleDash, "连字符分隔"},
	{MACStyleDot, "
…（已截断，原长 1699 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\netx\mac.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/netx/domain.go
- `content`: package netx

import (
	"regexp"
	"strconv"
	"strings"

	"mycloud-tools-admin/internal/resp"
)

// DomainInfo 是从任意输入中提取的域名信息。
type DomainInfo struct {
	Domain      string
	Host        string
	Registrable string
	TLD         string
	IsIP        bool
}

var schemePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.\-]*://`)

// ParseDomain 去掉协议、路径与端口，只保留主机名。
func ParseDomain(input string) (*DomainInf
…（已截断，原长 1766 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\netx\domain.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/data/http_status.csv
- `content`: code,phrase,chinese,detail
100,Continue,继续,请求已收到，请继续发送剩余部分
101,Switching Protocols,切换协议,服务器同意切换协议，如升级到 WebSocket
102,Processing,处理中,服务器已接受请求但尚未完成处理（WebDAV）
103,Early Hints,预提示,在最终响应前返回预加载链接
200,OK,请求成功,最常见的成功响应
201,Created,已创建,请求成功并创建了新资源
202,Accepted,已接受,请求已接受但尚未处理完成（异步任务）
203,Non-Authoritative Information,非授权信息,返回的是第三方副本
204,No Content,无内容,成功但没有返回主体，常用于 DELETE
205,Reset Content,重置内容,要求客户端重置视图
20
…（已截断，原长 2683 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\data\http_status.csv The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/data/mime_type.csv
- `content`: ext,mime,descr
html,text/html,网页
htm,text/html,网页
xhtml,application/xhtml+xml,XHTML 网页
css,text/css,样式表
js,text/javascript,JavaScript
mjs,text/javascript,JavaScript 模块
cjs,text/javascript,JavaScript 模块（CommonJS）
json,application/json,JSON 数据
jsonld,application/ld+json,JSON-LD 链接数据
xml,application/xml,XML 数据
txt,text/plain,纯文本
md,text/markdown,Markdown
markdown,text/markdown,Markdown
csv,text/csv,逗
…（已截断，原长 4561 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\data\mime_type.csv The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/data/port_info.csv
- `content`: port,protocol,service,description
0,TCP/UDP,Reserved,保留端口
1,TCP/UDP,tcpmux,TCP 端口多路复用
7,TCP/UDP,Echo,回显服务
9,TCP/UDP,Discard,丢弃服务
13,TCP/UDP,Daytime,日期时间服务
17,TCP/UDP,QOTD,每日一句
19,TCP/UDP,Chargen,字符生成服务
20,TCP,FTP-DATA,FTP 数据传输
21,TCP,FTP,FTP 控制连接
22,TCP,SSH / SFTP,安全远程登录与文件传输
23,TCP,Telnet,明文远程登录（不推荐）
25,TCP,SMTP,邮件传输（服务器间）
37,TCP/UDP,Time,时间协议
42,TCP,Nameserver,ARPA 主机名服务
43,TCP,WHOIS,Whois 域名注册信
…（已截断，原长 6546 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\data\port_info.csv The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/data/currency.csv
- `content`: code,name,symbol,cny
CNY,人民币,¥,1
USD,美元,$,7.1
EUR,欧元,€,7.7
GBP,英镑,£,9.0
JPY,日元,JP¥,0.047
HKD,港币,HK$,0.91
MOP,澳门元,MOP$,0.88
TWD,新台币,NT$,0.22
KRW,韩元,₩,0.0052
SGD,新加坡元,S$,5.3
AUD,澳大利亚元,A$,4.6
NZD,新西兰元,NZ$,4.2
CAD,加拿大元,C$,5.1
CHF,瑞士法郎,CHF,8.0
THB,泰铢,฿,0.2
MYR,马来西亚林吉特,RM,1.55
IDR,印尼盾,Rp,0.00044
PHP,菲律宾比索,₱,0.125
VND,越南盾,₫,0.00028
INR,印度卢比,₹,0.085
RUB,俄罗斯卢布,₽,0.075
AED,阿联酋迪拉姆,AED,1.93
SAR,沙特里亚尔,SAR,1.89
…（已截断，原长 561 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\data\currency.csv The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/data/holiday.csv
- `content`: date,name,statutory
2024-01-01,元旦,1
2024-02-10,春节,1
2024-02-11,春节,0
2024-02-12,春节,0
2024-02-13,春节,0
2024-02-14,春节,0
2024-02-15,春节,0
2024-02-16,春节,0
2024-02-17,春节,0
2024-04-04,清明节,1
2024-04-05,清明节,0
2024-04-06,清明节,0
2024-05-01,劳动节,1
2024-05-02,劳动节,0
2024-05-03,劳动节,0
2024-05-04,劳动节,0
2024-05-05,劳动节,0
2024-06-10,端午节,1
2024-09-15,中秋节,0
2024-09-16,中秋节,0
2024-09-17,中秋节,1
2024-10-01,国庆节,1
2024-10-02,国庆节,
…（已截断，原长 1329 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\data\holiday.csv The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/data/workday_swap.csv
- `content`: date
2024-02-04
2024-02-18
2024-04-07
2024-04-28
2024-05-11
2024-09-14
2024-09-29
2024-10-12
2025-01-26
2025-02-08
2025-04-27
2025-09-28
2025-10-11


```
File created successfully at: D:\code\mycloud-tools-admin\internal\data\workday_swap.csv The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/data/tax_bracket.csv
- `content`: scope,seq,min_amount,max_amount,rate,deduction
monthly,1,0,3000,0.03,0
monthly,2,3000,12000,0.10,210
monthly,3,12000,25000,0.20,1410
monthly,4,25000,35000,0.25,2660
monthly,5,35000,55000,0.30,4410
monthly,6,55000,80000,0.35,7160
monthly,7,80000,,0.45,15160
annual,1,0,36000,0.03,0
annual,2,36000,144000,0.10,2520
annual,3,144000,300000,0.20,16920
annual,4,300000,420000,0.25,31920
annual,5,420000,660
…（已截断，原长 478 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\data\tax_bracket.csv The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/data/oui.csv
- `content`: prefix,vendor
080007,Apple
080009,Hewlett-Packard
080020,Sun Microsystems / Oracle
080027,PCS Systemtechnik（VirtualBox 默认网卡）
08005A,IBM
00000C,Cisco Systems
00001B,Novell
0000AA,Xerox（PARC）
000569,VMware
00090F,Fortinet
000C29,VMware
001018,Broadcom
001422,Dell
001517,Intel Corporate
00155D,Microsoft（Hyper-V 虚拟网卡）
00163E,Xen / 阿里云等虚拟化平台
0016DB,Samsung Electronics
001882,Huawei Technologies
001A11,
…（已截断，原长 739 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\data\oui.csv The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/data/embed.go
- `content`: package data

import "embed"

// SeedFS 内嵌首次启动时导入 SQLite 的种子数据。
//
// oui.csv 与 port_info.csv 只是常用条目的起步集，
// 需要权威全量数据时用 APP_OUI_FILE / APP_PORT_FILE 指定 IEEE、IANA 的原始 CSV 导入。
//
//go:embed *.csv
var SeedFS embed.FS


```
File created successfully at: D:\code\mycloud-tools-admin\internal\data\embed.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/store.go
- `content`: package store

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
}

const schema = `
CREATE TABLE IF NOT EXISTS schema_meta (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TA
…（已截断，原长 4186 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\store\store.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/seed.go
- `content`: package store

import (
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"io/fs"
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
		{"http_status", "http_sta
…（已截断，原长 11134 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\store\seed.go The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/seed.go
- `old_string`: func loadOui(tx *sql.Tx, rows [][]string) error {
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
		if _, err :=
…（已截断，原长 502 字符）
- `new_string`: func loadOui(tx *sql.Tx, rows [][]string) error {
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
		if _, err :=
…（已截断，原长 475 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\store\seed.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/seed.go
- `old_string`: 	"io"
	"io/fs"
	"log"
- `new_string`: 	"io"
	"log"

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\store\seed.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/repo.go
- `content`: package store

import (
	"encoding/json"
	"errors"
	"fmt"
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

// StatusRow 对应前端状态码表格列 
…（已截断，原长 11657 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\store\repo.go The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/repo.go
- `old_string`: import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)
- `new_string`: import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\store\repo.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/repo.go
- `old_string`: // LookupOui 按 6 位十六进制前缀查厂商，未收录时返回 ok = false。
func (s *Store) LookupOui(prefix string) (vendor string, ok bool, err error) {
	err = s.db.QueryRow(`SELECT vendor FROM oui_vendor WHERE prefix = ?`, strings.ToUpper(prefix)).Scan(&vendor)
	if errors.Is(err, errors.New("sql: no rows in result set")) {
		return "", false, nil
	}
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			ret
…（已截断，原长 477 字符）
- `new_string`: // LookupOui 按 6 位十六进制前缀查厂商，未收录时返回 ok = false。
func (s *Store) LookupOui(prefix string) (vendor string, ok bool, err error) {
	err = s.db.QueryRow(`SELECT vendor FROM oui_vendor WHERE prefix = ?`, strings.ToUpper(prefix)).Scan(&vendor)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return vendor, true, nil
}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\store\repo.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/repo.go
- `old_string`: 	err = s.db.QueryRow(`SELECT rates, source, fetched_at FROM currency_rate WHERE base = ?`, base).
		Scan(&payload, &source, &unix)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return nil, "", time.Time{}, false, nil
		}
		return nil, "", time.Time{}, false, err
	}
- `new_string`: 	err = s.db.QueryRow(`SELECT rates, source, fetched_at FROM currency_rate WHERE base = ?`, base).
		Scan(&payload, &source, &unix)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", time.Time{}, false, nil
	}
	if err != nil {
		return nil, "", time.Time{}, false, err
	}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\store\repo.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/repo.go
- `old_string`: 	err = s.db.QueryRow(`SELECT payload, fetched_at FROM ip_geo WHERE ip = ?`, ip).Scan(&text, &unix)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return nil, time.Time{}, false, nil
		}
		return nil, time.Time{}, false, err
	}
- `new_string`: 	err = s.db.QueryRow(`SELECT payload, fetched_at FROM ip_geo WHERE ip = ?`, ip).Scan(&text, &unix)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, time.Time{}, false, nil
	}
	if err != nil {
		return nil, time.Time{}, false, err
	}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\store\repo.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/repo.go
- `old_string`: 	return rows, cursor.Err()
}

// ErrNoRows 供上层判断查询是否为空。
var ErrNoRows = fmt.Errorf("记录不存在")
- `new_string`: 	return rows, cursor.Err()
}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\store\repo.go (1 replacements). The file state is current in your context; no need to read it back.
```

基础层就绪，现在写中间件、路由和入口。

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/middleware/recovery.go
- `content`: package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/resp"
)

// Recovery 把 panic 转成 50001 响应，避免连接被直接掐断让前端只看到网络错误。
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("[panic] %s %s: %v\n%s", c.Request.Method, c.Request.URL.Path, rec
…（已截断，原长 620 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\middleware\recovery.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/middleware/cors.go
- `content`: package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CORS 放开跨域。开发环境前端走 vite 代理属于同源请求，这里主要服务于
// 前端直连 9020 端口或部署到不同域名的场景。
func CORS(allowOrigins []string) gin.HandlerFunc {
	allowAll := len(allowOrigins) == 0
	for _, origin := range allowOrigins {
		if origin == "*" {
			allowAll = true
			break
		}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin
…（已截断，原长 1175 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\middleware\cors.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/middleware/usage.go
- `content`: package middleware

import (
	"log"
	"strings"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/store"
)

// Usage 记录工具调用次数与最近使用时间，供首页/设置页展示使用热度。
// 只统计返回 code = 0 的成功请求，避免参数错误也被计入热度。
func Usage(st *store.Store, enabled bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if !enabled || c.Writer.Status() != 200 {
			return
		}
		category, toolID, ok := parseToolPath(c.F
…（已截断，原长 1110 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\middleware\usage.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/handler/handler.go
- `content`: package handler

import (
	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/config"
	"mycloud-tools-admin/internal/param"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/service"
)

// Action 是一次工具接口的处理逻辑：入参已统一收敛成 param.Values，
// 返回的 data 会被包进 {code, message, data} 信封。
type Action func(c *gin.Context, values param.Values) (any, error)

// API 汇集全部接口的依赖。
type API stru
…（已截断，原长 1205 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\handler\handler.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/service.go
- `content`: package service

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"mycloud-tools-admin/internal/config"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)

// Services 汇集需要访问网络或数据库的业务逻辑，由 handler 调用。
type Services struct {
	Cfg   *config.Config
	Store *store.Store
	// Client 用于请求第三方公共服务（归属地、汇率、RDAP），带统一超时。
	Client *http.Client
}

func New(cfg 
…（已截断，原长 4390 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\service\service.go The file state is current in your context; no need to read it back.
```

> 🗜 上下文压缩（status=completed）

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/config/config.go

```
1	package config
2	
3	import (
4		"os"
5		"strconv"
6		"strings"
7		"time"
8	)
9	
10	// Config 汇集全部运行期配置，均通过环境变量覆盖，未设置时使用默认值。
11	type Config struct {
12		// Addr 监听地址。前端 vite 代理固定指向 127.0.0.1:9020，改动需同步修改 vite.config.ts。
13		Addr string
14		// GinMode 取值 debug / release / test。
15		GinMode string
16		// DBPath SQLite 文件路径，父目录不存在时自动创建。
17		DBPath string
18		// AllowOrigins CORS 允许的来源，"*" 表示放开。开发环境走 vite 代理属于同源，通常用不到。
19		AllowOrigins []string
20		// Timezone 输出时间使用的时区。
21		Timezone *time.Location
22		// UpstreamTimeout 调用第三方服务（归属地、汇率、RDAP、代理请求）的超时。
23		UpstreamTimeout time.Duration
24		// GeoTT
…（已截断，原长 3031 字符）
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/config/config.go
- `old_string`: 	// RecordUsage 是否记录工具调用统计。
	RecordUsage bool
}
- `new_string`: 	// RecordUsage 是否记录工具调用统计。
	RecordUsage bool
	// AllowPrivateTargets 是否允许 ping / HTTPS 证书 / 请求头代理等接口访问内网与回环地址。
	// 默认关闭：这些接口会由服务端主动发起连接，放开后等于对外提供 SSRF 跳板。
	AllowPrivateTargets bool
}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\config\config.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/config/config.go
- `old_string`: 	return &Config{
		Addr:            envString("APP_ADDR", ":9020"),
		GinMode:         envString("APP_GIN_MODE", "release"),
		DBPath:          envString("APP_DB_PATH", "data/tools.db"),
		AllowOrigins:    envList("APP_ALLOW_ORIGINS", "*"),
		Timezone:        loc,
		UpstreamTimeout: envDuration("APP_UPSTREAM_TIMEOUT", 10*time.Second),
		GeoTTL:          envDuration("APP_GEO_TTL", 24*time.Hour),
		
…（已截断，原长 705 字符）
- `new_string`: 	return &Config{
		Addr:                envString("APP_ADDR", ":9020"),
		GinMode:             envString("APP_GIN_MODE", "release"),
		DBPath:              envString("APP_DB_PATH", "data/tools.db"),
		AllowOrigins:        envList("APP_ALLOW_ORIGINS", "*"),
		Timezone:            loc,
		UpstreamTimeout:     envDuration("APP_UPSTREAM_TIMEOUT", 10*time.Second),
		GeoTTL:              envDuration("APP
…（已截断，原长 821 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\config\config.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-web/src
- `pattern`: ssl-cert-check
- `-n`: True
- `output_mode`: content

```
..\mycloud-tools-web\src\tools\network\index.ts:855:    id: 'ssl-cert-check',
..\mycloud-tools-web\src\tools\network\index.ts:861:    api: { method: 'GET', path: `${CATEGORY}/ssl-cert-check`, note: '后端使用 OpenSSL 读取证书链、SAN、有效期与协议版本' },
..\mycloud-tools-web\src\tools\network\index.ts:913:          ? '本地模式已确认站点使用 HTTPS 并给出可达性；证书明细（颁发者、有效期、SAN、TLS 版本）请在后端模式下调用 GET /api/v1/network/ssl-cert-check?host=<域名> 获取。'
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/network/index.ts
- `limit`: 70
- `offset`: 850

```
850	      return { table: rows, stats: `内置 ${COMMON_PORTS.length} 个常用端口，本次匹配 ${rows.length} 条` }
851	    },
852	  },
853	
854	  {
855	    id: 'ssl-cert-check',
856	    name: 'SSL 证书检查',
857	    category: 'network',
858	    description: '检查站点 HTTPS 可达性；证书颁发者、有效期等明细由后端读取',
859	    keywords: ['ssl', 'tls', '证书', 'https', '有效期', 'cert'],
860	    kind: 'lookup',
861	    api: { method: 'GET', path: `${CATEGORY}/ssl-cert-check`, note: '后端使用 OpenSSL 读取证书链、SAN、有效期与协议版本' },
862	    fields: [
863	      { key: 'url', label: '站点地址', kind: 'text', default: 'https://www.mozilla.org', mono: true, required: tr
…（已截断，原长 3411 字符）
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/ssl.go
- `content`: package service

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/url"
	"strings"
	"time"

	"mycloud-tools-admin/internal/resp"
)

// tlsVersions 用于探测站点支持的全部 TLS 版本。
var tlsVersions = []struct {
	name    string
	version uint16
}{
	{"TLS 1.3", tls.VersionTLS13},
	{"TLS 1.2", tls.VersionTLS12},
	{"TLS 1.1", tls.
…（已截断，原长 13595 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\service\ssl.go The file state is current in your context; no need to read it back.
```

**🔧 Bash**  `status=completed`
- `command`: cd "D:/code/mycloud-tools-admin" && sed -i 's/\bgin_H\b/map[string]any/g; s/&net_Dialer{/\&net.Dialer{/g' internal/service/ssl.go && grep -n "map\[string\]any\|net.Dialer\|\"net\"" internal/service/ssl.go | head -30
- `description`: Replace placeholder type names in ssl.go

```
33:func (s *Services) CheckSSL(ctx context.Context, rawURL string, timeout time.Duration) (map[string]any, error) {
63:	checklist := []map[string]any{
80:		checklist = append(checklist, map[string]any{
85:		return map[string]any{
103:		checklist = append(checklist, map[string]any{
108:		return map[string]any{
142:		map[string]any{"item": "站点可达性", "result": "可达", "note": fmt.Sprintf("TLS 握手耗时 %.1f ms", float64(cost.Microseconds())/1000)},
143:		map[string]any{"item": "证书颁发者", "result": issuerText(leaf), "note": "由服务端证书链读取，等同 openssl 的 issuer 字段"},
144:		map[string]any{
149:		map[string]any{"ite
…（已截断，原长 1248 字符）
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/ssl.go
- `old_string`: 	"encoding/pem"
	"fmt"
	"math/big"
	"net/url"
- `new_string`: 	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/url"

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\ssl.go (1 replacements). The file changed since your last read. Your edit was applied to the current contents; read it before relying on surrounding changes you have not seen.
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-web/src/tools/network/index.ts
- `pattern`: id: 'ping-test'
- `-n`: True
- `output_mode`: content

```
440:    id: 'ping-test',
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/network/index.ts
- `limit`: 70
- `offset`: 438

```
438	
439	  {
440	    id: 'ping-test',
441	    name: 'Ping 测试',
442	    category: 'network',
443	    description: '通过 HTTP 探测目标可达性与往返延迟（浏览器无法发送 ICMP）',
444	    keywords: ['ping', '延迟', '连通性', '测速', 'latency'],
445	    kind: 'lookup',
446	    api: { method: 'POST', path: `${CATEGORY}/ping-test`, note: '后端使用真实 ICMP，返回 TTL 与丢包率' },
447	    fields: [
448	      { key: 'target', label: '目标域名或 URL', kind: 'text', default: 'https://www.baidu.com', mono: true, required: true },
449	      { key: 'count', label: '探测次数', kind: 'int', default: 5, min: 1, max: 20, colSpan: 8 },
450	      { key: 'interval', l
…（已截断，原长 3645 字符）
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/ping.go
- `content`: package service

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
	"mycloud-tools-admin/internal/resp"
)

const (
	icmpProtocolIPv4 = 1
	icmpProtocolIPv6 = 58
	echoPayloadText  = "cloudtools-ping"
)

type pingProbe struct {
	mode     string // ICMP（特权） / ICMP（UDP） / TCP 连接
	network  string // ip4:icmp / udp4 / ip
…（已截断，原长 10668 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\service\ping.go The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/service.go
- `old_string`: // GuardHost 拦截指向内网、回环与链路本地地址的目标，防止接口被当作 SSRF 跳板。
// 通过 APP_ALLOW_PRIVATE_TARGETS=true 可显式放开（内网调试场景）。
func (s *Services) GuardHost(ctx context.Context, host string, port int) error {
	if s.Cfg.AllowPrivateTargets {
		return nil
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return resp.BadParam("无法解析目标地址 %s：%v", host, err)
	}
	for _, ip := range ips {
		if isPrivate
…（已截断，原长 651 字符）
- `new_string`: // GuardHost 拦截指向内网、回环与链路本地地址的目标，防止接口被当作 SSRF 跳板。
// 通过 APP_ALLOW_PRIVATE_TARGETS=true 可显式放开（内网调试场景）。
func (s *Services) GuardHost(ctx context.Context, host string) error {
	if s.Cfg.AllowPrivateTargets {
		return nil
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return resp.BadParam("无法解析目标地址 %s：%v", host, err)
	}
	for _, ip := range ips {
		if isPrivateIP(ip.IP) 
…（已截断，原长 557 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\service.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/ssl.go
- `old_string`: 	isHTTPS := parsed.Scheme == "https"

	if err = s.GuardHost(ctx, host, atoiDefault(port, 443)); err != nil {
		return nil, err
	}
- `new_string`: 	isHTTPS := parsed.Scheme == "https"

	portNumber := atoiDefault(port, 0)
	if portNumber < 1 || portNumber > 65535 {
		return nil, resp.OutOfRange("端口超出 1-65535：%s", port)
	}
	if err = s.GuardHost(ctx, host); err != nil {
		return nil, err
	}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\ssl.go (1 replacements).
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/ping.go
- `old_string`: 	if err = s.GuardHost(ctx, host, 0); err != nil {
		return nil, err
	}

	ip, isV6, err := s.resolvePingTarget(ctx, host)
	if err != nil {
		return nil, err
	}

	probe := pickProbe(isV6)
	conn, connErr := openICMP(probe)
	if connErr == nil {
		defer conn.Close()
		return s.runICMPPing(ctx, conn, probe, host, ip, count, interval, deadline), nil
	}
- `new_string`: 	if err = s.GuardHost(ctx, host); err != nil {
		return nil, err
	}

	ip, isV6, err := s.resolvePingTarget(ctx, host)
	if err != nil {
		return nil, err
	}

	probe := pickProbe(isV6)
	conn, network, connErr := openICMP(probe)
	if connErr == nil {
		defer conn.Close()
		probe.network = network
		return s.runICMPPing(ctx, conn, probe, host, ip, count, interval, deadline), nil
	}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\ping.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/ping.go
- `old_string`: func openICMP(probe pingProbe) (*icmp.PacketConn, error) {
	local := "0.0.0.0"
	if probe.protocol == icmpProtocolIPv6 {
		local = "::"
	}
	conn, err := icmp.ListenPacket(probe.network, local)
	if err == nil {
		return conn, nil
	}
	// Linux 允许非特权 ICMP（udp4/udp6），Windows 与 macOS 需要特权套接字。
	udpNetwork := "udp4"
	if probe.protocol == icmpProtocolIPv6 {
		udpNetwork = "udp6"
	}
	udpConn, udpErr := icmp
…（已截断，原长 787 字符）
- `new_string`: func openICMP(probe pingProbe) (*icmp.PacketConn, string, error) {
	local := "0.0.0.0"
	if probe.protocol == icmpProtocolIPv6 {
		local = "::"
	}
	conn, err := icmp.ListenPacket(probe.network, local)
	if err == nil {
		return conn, probe.network, nil
	}
	// Linux 允许非特权 ICMP（udp4/udp6），Windows 与 macOS 需要特权套接字。
	udpNetwork := "udp4"
	if probe.protocol == icmpProtocolIPv6 {
		udpNetwork = "udp6"
	}
	
…（已截断，原长 826 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\ping.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/ping.go
- `old_string`: 	mode := probe.mode
	if !privileged {
		mode = strings.Replace(mode, "特权", "UDP", 1)
	}
	return buildPingResult(host, ip, mode, count, rows, latencies, ttls, icmpNote(host, mode, ttls))
- `new_string`: 	mode := "ICMP（UDP 套接字）"
	if privileged {
		mode = "ICMP（特权套接字）"
	}
	if probe.protocol == icmpProtocolIPv6 {
		mode = strings.Replace(mode, "ICMP", "ICMPv6", 1)
	}
	return buildPingResult(host, ip, mode, count, rows, latencies, ttls, icmpNote(host, mode, ttls))

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\ping.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/ping.go
- `old_string`: 		sentAt := time.Now()
		rtt, ttl, status, note := sendEcho(ctx, conn, probe, ip, id, seq, privileged, sentAt, deadline)
		row := map[string]any{
			"seq":    fmt.Sprint(seq),
			"status": status,
			"ms":     "-",
			"time":   sentAt.In(s.Cfg.Timezone).Format("15:04:05"),
		}
		if ttl > 0 {
			row["status"] = fmt.Sprintf("%s（TTL %d）", status, ttl)
		}
		if rtt >= 0 {
			row["ms"] = fmt.Sprintf("%
…（已截断，原长 574 字符）
- `new_string`: 		sentAt := time.Now()
		rtt, ttl, status, _ := sendEcho(ctx, conn, probe, ip, id, seq, privileged, sentAt, deadline)
		row := map[string]any{
			"seq":    fmt.Sprint(seq),
			"status": status,
			"ms":     "-",
			"time":   sentAt.In(s.Cfg.Timezone).Format("15:04:05"),
		}
		if ttl > 0 {
			row["status"] = fmt.Sprintf("%s（TTL %d）", status, ttl)
		}
		if rtt >= 0 {
			row["ms"] = fmt.Sprintf("%.2f
…（已截断，原长 529 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\ping.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-web/src/tools/network/index.ts
- `pattern`: id: 'http-header-lookup'
- `-n`: True
- `output_mode`: content

```
513:    id: 'http-header-lookup',
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/network/index.ts
- `limit`: 85
- `offset`: 511

```
511	
512	  {
513	    id: 'http-header-lookup',
514	    name: 'HTTP Header 查询',
515	    category: 'network',
516	    description: '发起真实请求查看可读取的响应头、状态码与耗时',
517	    keywords: ['http', 'header', '响应头', 'cors', '状态码'],
518	    kind: 'lookup',
519	    api: { method: 'GET', path: `${CATEGORY}/http-header-lookup`, note: '后端代理请求，返回完整响应头与重定向链' },
520	    fields: [
521	      { key: 'url', label: '目标 URL', kind: 'text', default: 'https://httpbin.org/get', mono: true, required: true },
522	      {
523	        key: 'method',
524	        label: '请求方法',
525	        kind: 'radio',
526	        default: 'GET',

…（已截断，原长 3862 字符）
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/header.go
- `content`: package service

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"mycloud-tools-admin/internal/resp"
)

const (
	maxRedirects   = 8
	maxBodyDrain   = 64 << 10
	defaultUAForPr = "Mozilla/5.0 (compatible; CloudToolsBackend/1.0; +https://github.com/)"
)

type redirectHop struct {
	URL      string
	Status   int
	Location string
	Cost     time.D
…（已截断，原长 8440 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\service\header.go The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/header.go
- `old_string`: 	_, _ = io.CopyN(io.Discard, response.Body, maxBodyDrain)

	for _, hop := range hops {
		hop.Cost = 0
	}
	rows = headerRows(response.Header)
- `new_string`: 	_, _ = io.CopyN(io.Discard, response.Body, maxBodyDrain)

	rows = headerRows(response.Header)

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\header.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/header.go
- `old_string`: type redirectHop struct {
	URL      string
	Status   int
	Location string
	Cost     time.Duration
}
- `new_string`: type redirectHop struct {
	URL      string
	Status   int
	Location string
}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\header.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Bash**  `status=completed`
- `command`: cd "D:/code/mycloud-tools-admin" && sed -i 's/defaultUAForPr/proxyUserAgent/g' internal/service/header.go && grep -n "proxyUserAgent" internal/service/header.go
- `description`: Rename UA constant in header.go

```
21:	proxyUserAgent = "Mozilla/5.0 (compatible; CloudToolsBackend/1.0; +https://github.com/)"
101:	request.Header.Set("User-Agent", proxyUserAgent)
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-web/src/tools/network/index.ts
- `pattern`: id: '(dns-lookup|domain-resolve|ipv6-lookup|whois-lookup|ip-lookup)'
- `-n`: True
- `output_mode`: content

```
78:    id: 'ip-lookup',
218:    id: 'ipv6-lookup',
278:    id: 'dns-lookup',
326:    id: 'domain-resolve',
377:    id: 'whois-lookup',
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/network/index.ts
- `limit`: 165
- `offset`: 276

```
276	
277	  {
278	    id: 'dns-lookup',
279	    name: 'DNS 查询',
280	    category: 'network',
281	    description: '查询 A、AAAA、MX、TXT、NS、SOA 等记录（浏览器直连 DoH）',
282	    keywords: ['dns', 'A记录', 'MX', 'TXT', '解析', 'doh'],
283	    kind: 'lookup',
284	    api: { method: 'GET', path: `${CATEGORY}/dns-lookup`, note: '后端使用系统解析器，可查询内网域名' },
285	    fields: [
286	      { key: 'domain', label: '域名', kind: 'text', default: 'example.com', mono: true, required: true },
287	      { key: 'types', label: '记录类型', kind: 'multiselect', default: ['A', 'AAAA', 'MX', 'TXT', 'NS'], options: DNS_RECORD_TYPES.map((type) =>
…（已截断，原长 7944 字符）
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-web/src/tools/network/lib.ts
- `pattern`: DNS_RECORD_TYPES|DNS_STATUS|PROVIDER_OPTIONS|function dnsType|function resolveDoh|function answerRows|function dnsStatusName
- `-n`: True
- `output_mode`: content

```
404:export const DNS_RECORD_TYPES = ['A', 'AAAA', 'CNAME', 'MX', 'TXT', 'NS', 'SOA', 'PTR', 'CAA', 'SRV'] as const
428:export function dnsTypeCode(type: string): number {
432:export function dnsTypeName(code: number): string {
436:export const DNS_STATUS: Record<number, string> = {
445:export function dnsStatusName(code: number): string {
446:  return DNS_STATUS[code] ?? `未知状态码 ${code}`
450:export async function resolveDoh(name: string, type: string, provider: string): Promise<DohResponse> {
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/network/lib.ts
- `limit`: 80
- `offset`: 399

```
399	    default:
400	      return pairs.join(':')
401	  }
402	}
403	
404	export const DNS_RECORD_TYPES = ['A', 'AAAA', 'CNAME', 'MX', 'TXT', 'NS', 'SOA', 'PTR', 'CAA', 'SRV'] as const
405	
406	export interface DohAnswer {
407	  name: string
408	  type: number
409	  TTL: number
410	  data: string
411	}
412	
413	export interface DohResponse {
414	  Status: number
415	  TC?: boolean
416	  RD?: boolean
417	  RA?: boolean
418	  AD?: boolean
419	  CD?: boolean
420	  Question?: { name: string; type: number }[]
421	  Answer?: DohAnswer[]
422	  Authority?: DohAnswer[]
423	  Comment?: string
424	}
425	

…（已截断，原长 2854 字符）
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/dns.go
- `content`: package service

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net"
	"strings"
	"time"

	"golang.org/x/net/dns/dnsmessage"
	"mycloud-tools-admin/internal/netx"
	"mycloud-tools-admin/internal/resp"
)

// dnsServers 映射前端 provider 选项到具体的 UDP 53 服务端。
var dnsServers = map[string]string{
	"google":     "8.8.8.8:53",
	"cloudflare": "1.1.1.1:53",
	"aliyun":     "223.5.5.5:53",
	"dnspod":     "119.29.29.29:
…（已截断，原长 14984 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\service\dns.go The file state is current in your context; no need to read it back.
```

**🔧 Bash**  `status=completed`
- `command`: cd "C:/Users/zwt98/go/pkg/mod/golang.org/x" && ls -d net@* 2>/dev/null
- `description`: Locate x/net module in GOPATH

```
net@v0.51.0
net@v0.63.0

Shell cwd was reset to D:\code\mycloud-tools-admin
```

**🔧 Grep**  `status=completed`
- `path`: C:/Users/zwt98/go/pkg/mod/golang.org/x/net@v0.63.0/dns/dnsmessage/message.go
- `pattern`: type ResourceBody|CompressionOff|func \(r \*AResource\) pack|type compression|Pack\(msg \[\]byte
- `-n`: True
- `output_mode`: content

```
511:type ResourceBody interface {
2581:func (r *AResource) pack(msg []byte, compression map[string]uint16, compressionOff int) ([]byte, error) {
```

**🔧 Read**  `status=completed`
- `file_path`: C:/Users/zwt98/go/pkg/mod/golang.org/x/net@v0.63.0/dns/dnsmessage/message.go
- `limit`: 20
- `offset`: 508

```
508	}
509	
510	// A ResourceBody is a DNS resource record minus the header.
511	type ResourceBody interface {
512		// pack packs a Resource except for its header.
513		pack(msg []byte, compression map[string]uint16, compressionOff int) ([]byte, error)
514	
515		// realType returns the actual type of the Resource. This is used to
516		// fill in the header Type field.
517		realType() Type
518	
519		// GoString implements fmt.GoStringer.GoString.
520		GoString() string
521	}
522	
523	// pack appends the wire format of the Resource to msg.
524	func (r *Resource) pack(msg []byte, compression map[s
…（已截断，原长 718 字符）
```

**🔧 Grep**  `status=completed`
- `path`: C:/Users/zwt98/go/pkg/mod/golang.org/x/net@v0.63.0/dns/dnsmessage/message.go
- `pattern`: func unpackResourceBody|default:|return nil, errUnknownType|UnknownResource
- `-n`: True
- `head_limit`: 40
- `output_mode`: content

```
1067:// UnknownResource parses a single UnknownResource.
1071:func (p *Parser) UnknownResource() (UnknownResource, error) {
1073:		return UnknownResource{}, ErrNotStarted
1075:	r, err := unpackUnknownResource(p.resHeaderType, p.msg, p.off, p.resHeaderLength)
1077:		return UnknownResource{}, err
1620:// UnknownResource adds a single UnknownResource.
1621:func (b *Builder) UnknownResource(h ResourceHeader, r UnknownResource) error {
1632:		return &nestedError{"UnknownResource body", err}
2101:		default:
2148:		default:
2182:func unpackResourceBody(msg []byte, off int, hdr ResourceHeader) (Resour
…（已截断，原长 1362 字符）
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/dns.go
- `old_string`: 	answers := make([]dnsAnswer, 0, len(payload))
	for _, resource := range payload {
		if resource.header.Name.String() != "" && !strings.EqualFold(strings.TrimSuffix(resource.header.Name.String(), "."), name) &&
			resource.header.Type != dnsmessage.TypeCNAME {
			// 仍保留 CNAME 与通配应答，便于展示解析链
			_ = resource
		}
		answers = append(answers, dnsAnswer{
			recordType: recordType,
			name:       strings.
…（已截断，原长 608 字符）
- `new_string`: 	answers := make([]dnsAnswer, 0, len(payload))
	for _, resource := range payload {
		answers = append(answers, dnsAnswer{
			recordType: recordType,
			name:       strings.TrimSuffix(resource.header.Name.String(), "."),
			ttl:        fmt.Sprint(resource.header.TTL),
			data:       formatResource(resource.header.Type, resource.body),
		})
	}
	return int(header.RCode), answers
}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\dns.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/dns.go
- `old_string`: 	case *dnsmessage.OPTResource:
		return fmt.Sprintf("（OPT %d 字节）", len(resource.Options))
	default:
		return fmt.Sprintf("（%s 类型暂不支持文本化，原始 %d 字节）", kind.String(), bodyLen(body))
	}
}

func bodyLen(body dnsmessage.ResourceBody) int {
	if body == nil {
		return 0
	}
	return len(body.Pack(make([]byte, 0, 256), dnsmessage.CompressionOff) /*nolint*/)
}
- `new_string`: 	case *dnsmessage.OPTResource:
		return fmt.Sprintf("（OPT %d 字节）", len(resource.Options))
	case *dnsmessage.UnknownResource:
		if kind == 257 {
			return formatCAA(resource.Data)
		}
		if len(resource.Data) == 0 {
			return fmt.Sprintf("（%s 类型无数据）", kind.String())
		}
		return fmt.Sprintf("（%s 类型暂不支持文本化，%d 字节原始数据）", kind.String(), len(resource.Data))
	default:
		return fmt.Sprintf("（%s 类型暂不支持文本化）"
…（已截断，原长 889 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\dns.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/whois.go
- `content`: package service

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
	"time"

	"mycloud-tools-admin/internal/netx"
	"mycloud-tools-admin/internal/resp"
)

const (
	whoisPort       = "43"
	whoisTimeout    = 8 * time.Second
	whoisMaxBytes   = 1 << 20
	ianaWhoisServer = "whois.iana.org"
)

// whoisServers 常用 TLD 的权威 whois 服务器，命中后可少一次 IANA 查询。
var whoisServers = map
…（已截断，原长 17633 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\service\whois.go The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/whois.go
- `old_string`: type rdapResponse struct {
	LDHName     string       `json:"ldhName"`
	Handle      string       `json:"handle"`
	Status      []string     `json:"status"`
	Events      []rdapEvent  `json:"events"`
	Entities    []rdapEntity `json:"entities"`
	Nameservers []rdapNS     `json:"nameservers"`
	SecureDNS   *rdapDNSSEC  `json:"secureDNS"`
}
- `new_string`: type rdapResponse struct {
	LDHName     string       `json:"ldhName"`
	Handle      string       `json:"handle"`
	Status      []string     `json:"status"`
	Events      []rdapEvent  `json:"events"`
	Entities    []rdapEntity `json:"entities"`
	Nameservers []rdapNS     `json:"nameservers"`
	SecureDNS   *rdapDNSSEC  `json:"secureDNS"`

	raw []byte
}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\whois.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/whois.go
- `old_string`: 	endpoint := "https://rdap.org/domain/" + url.PathEscape(domain)
	request, err := http_NewRequest(requestCtx, "GET", endpoint)
	if err != nil {
		return nil, err
	}
- `new_string`: 	endpoint := "https://rdap.org/domain/" + url.PathEscape(domain)
	request, err := http.NewRequestWithContext(requestCtx, "GET", endpoint)
	if err != nil {
		return nil, err
	}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\whois.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/whois.go
- `old_string`: import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
	"time"

	"mycloud-tools-admin/internal/netx"
	"mycloud-tools-admin/internal/resp"
)
- `new_string`: import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"mycloud-tools-admin/internal/netx"
	"mycloud-tools-admin/internal/resp"
)

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\whois.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/whois.go
- `old_string`: 	raw := ""
	if wantRaw {
		var pretty strings.Builder
		if err := json.Indent(&builder, stripRaw(data.raw), "  ", "  "); err == nil {
			raw = builder.String()
		} else {
			raw = string(data.raw)
		}
	}

	return map[string]any{"info": info, "events": events, "rawJson": raw}
}

func stripRaw(payload []byte) []byte { return payload }
- `new_string`: 	raw := ""
	if wantRaw && len(data.raw) > 0 {
		var pretty strings.Builder
		if err := json.Indent(&builder, data.raw, "", "  "); err == nil {
			raw = builder.String()
		} else {
			raw = string(data.raw)
		}
	}

	return map[string]any{"info": info, "events": events, "rawJson": raw}
}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\whois.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/whois.go
- `old_string`: // queryWhois43 直连 43 端口 whois：先查注册局服务器，再跟随 referral 到权威服务器。
func (s *Services) queryWhois43(ctx context.Context, domain string) (string, string, error) {
	tld := strings.ToLower(domain)
	if index := strings.Index(tld, "."); index >= 0 {
		tld = tld[index+1:]
	}
	server, ok := whoisServers[tld]
	if !ok {
		// 二级 TLD（如 com.cn）优先整体匹配
		if full, found := whoisServers[strings.ToLower(lastTwoLabels(dom
…（已截断，原长 1409 字符）
- `new_string`: // queryWhois43 直连 43 端口 whois：先查注册局服务器，再跟随 referral 到权威服务器。
func (s *Services) queryWhois43(ctx context.Context, domain string) (string, string, error) {
	server := pickWhoisServer(domain)
	if server == "" {
		tld := domain[strings.LastIndex(domain, ".")+1:]
		ianaText, err := whoisDial(ctx, ianaWhoisServer, tld)
		if err != nil {
			return "", "", fmt.Errorf("IANA whois 查询失败：%w", err)
		}
		serv
…（已截断，原长 1402 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\whois.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/whois.go
- `old_string`: func findWhoisField(text string) string {
	if value := findField(text, "whois"); value != "" {
		return value
	}
	return ""
}

func findField(text string, keys ...string) string {
- `new_string`: func findField(text string, keys ...string) string {

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\whois.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/network/index.ts
- `limit`: 142
- `offset`: 76

```
76	export const networkTools: ToolDefinition[] = [
77	  {
78	    id: 'ip-lookup',
79	    name: 'IP 地址查询',
80	    category: 'network',
81	    description: 'IP 基础信息：类型、分类、进制表示，可选联网查询归属地',
82	    keywords: ['ip', 'ipv4', '查询', '归属地', '内网', '公网'],
83	    kind: 'lookup',
84	    api: { method: 'GET', path: `${CATEGORY}/ip-lookup`, note: '后端返回归属地、ASN 与运营商信息' },
85	    fields: [
86	      { key: 'ip', label: 'IP 地址', kind: 'text', default: '192.168.1.100', mono: true, required: true },
87	      { key: 'remote', label: '联网查询归属地', kind: 'switch', default: true, colSpan: 12 },
88	      { key: 'self', labe
…（已截断，原长 6058 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/repo.go

```
1	package store
2	
3	import (
4		"database/sql"
5		"encoding/json"
6		"errors"
7		"strings"
8		"time"
9	)
10	
11	// PortRow 是端口查询的一行，字段名对应前端表格列 port / protocol / service / category / description。
12	type PortRow struct {
13		Port        int    `json:"port"`
14		Protocol    string `json:"protocol"`
15		Service     string `json:"service"`
16		Category    string `json:"category"`
17		Description string `json:"description"`
18	}
19	
20	// StatusRow 对应前端状态码表格列 code / phrase / chinese / category / detail。
21	type StatusRow struct {
22		Code     int    `json:"code"`
23		Phrase   string `json:"phrase"
…（已截断，原长 13086 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/netx/ipv4.go
- `limit`: 60

```
1	package netx
2	
3	import (
4		"fmt"
5		"strconv"
6		"strings"
7	
8		"mycloud-tools-admin/internal/resp"
9	)
10	
11	// IPv4Info 是一次 IPv4 分析的全部结果，字段与前端 network/lib.ts 的 Ipv4Info 对应。
12	type IPv4Info struct {
13		Parts       []int
14		Text        string
15		Int         uint32
16		Hex         string
17		Binary      string
18		Octal       string
19		ClassName   string
20		IsPrivate   bool
21		IsLoopback  bool
22		IsMulticast bool
23		IsLinkLocal bool
24		IsReserved  bool
25		IsBroadcast bool
26		Scope       string
27	}
28	
29	// ParseIPv4 校验并拆分点分十进制 IPv4，非法时返回面向用户的中文错误。
30	func ParseIPv4(input st
…（已截断，原长 1497 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/netx/ipv4.go
- `limit`: 70
- `offset`: 60

```
60	
61	// AnalyzeIPv4 输出类别、作用域与各种进制表示。
62	func AnalyzeIPv4(input string) (*IPv4Info, error) {
63		parts, err := ParseIPv4(input)
64		if err != nil {
65			return nil, err
66		}
67		value := IPv4ToInt(parts)
68		first := parts[0]
69	
70		className := "E 类（保留）"
71		switch {
72		case first < 128:
73			className = "A 类"
74		case first < 192:
75			className = "B 类"
76		case first < 224:
77			className = "C 类"
78		case first < 240:
79			className = "D 类（组播）"
80		}
81	
82		isPrivate := first == 10 ||
83			(first == 172 && parts[1] >= 16 && parts[1] <= 31) ||
84			(first == 192 && parts[1] == 168)
85		
…（已截断，原长 1956 字符）
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-admin/internal/netx
- `pattern`: ^func (ExpandIPv6|CompressIPv6|IPv6Type|IPv6ReversePtr|NormalizeMAC|FormatMAC|MACBytes|ParseDomain)
- `-n`: True
- `output_mode`: content

```
internal\netx\domain.go:23:func ParseDomain(input string) (*DomainInfo, error) {
internal\netx\mac.go:31:func NormalizeMAC(input string) (string, error) {
internal\netx\mac.go:46:func FormatMAC(clean, style string) string {
internal\netx\mac.go:62:func MACBytes(clean string) []int {
internal\netx\ipv6.go:12:func ExpandIPv6(input string) (string, error) {
internal\netx\ipv6.go:77:func CompressIPv6(full string) string {
internal\netx\ipv6.go:116:func IPv6Type(full string) string {
internal\netx\ipv6.go:140:func IPv6ReversePtr(full string) string {
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/geo.go
- `content`: package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"mycloud-tools-admin/internal/netx"
	"mycloud-tools-admin/internal/resp"
)

// geoProvider 归属地上游，与前端本地模式使用同一个数据源，保证两种模式口径一致。
const geoProvider = "https://ipwho.is/"

type geoResponse struct {
	Success     *bool  `json:"success"`
	Message     string `json:"message"`
	IP          str
…（已截断，原长 6923 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\service\geo.go The file state is current in your context; no need to read it back.
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-admin/internal/netx
- `pattern`: ReversePtr|^func 
- `-n`: True
- `output_mode`: content

```
internal\netx\mac.go:31:func NormalizeMAC(input string) (string, error) {
internal\netx\mac.go:46:func FormatMAC(clean, style string) string {
internal\netx\mac.go:62:func MACBytes(clean string) []int {
internal\netx\mac.go:71:func macPairs(clean string, size int) []string {
internal\netx\ipv6.go:12:func ExpandIPv6(input string) (string, error) {
internal\netx\ipv6.go:77:func CompressIPv6(full string) string {
internal\netx\ipv6.go:116:func IPv6Type(full string) string {
internal\netx\ipv6.go:139:// IPv6ReversePtr 生成 ip6.arpa 反向解析域名。
internal\netx\ipv6.go:140:func IPv6ReversePtr(full string) s
…（已截断，原长 1580 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/netx/ipv4.go
- `limit`: 30
- `offset`: 128

```
128			Scope:       scope,
129		}, nil
130	}
131	
132	// SubnetInfo 是 CIDR 子网分析结果。
133	type SubnetInfo struct {
134		CIDR           string
135		Network        string
136		Broadcast      string
137		Mask           string
138		MaskBinary     string
139		Wildcard       string
140		FirstHost      string
141		LastHost       string
142		TotalAddresses uint64
143		UsableHosts    uint64
144		Prefix         int
145		ClassName      string
146		Scope          string
147	}
148	
149	// AnalyzeSubnet 计算网络地址、广播地址、可用主机范围；prefix >= 31 时按点对点链路处理。
150	func AnalyzeSubnet(input string) (*SubnetInfo, error) {
151		f
…（已截断，原长 826 字符）
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/netx/ipv4.go
- `old_string`: 		Scope:       scope,
	}, nil
}

// SubnetInfo 是 CIDR 子网分析结果。
- `new_string`: 		Scope:       scope,
	}, nil
}

// IPv4ReversePtr 生成 in-addr.arpa 反向解析域名，例如 1.2.3.4 → 4.3.2.1.in-addr.arpa。
func IPv4ReversePtr(parts []int) string {
	reversed := make([]string, len(parts))
	for i, part := range parts {
		reversed[len(parts)-1-i] = strconv.Itoa(part)
	}
	return strings.Join(reversed, ".") + ".in-addr.arpa"
}

// SubnetInfo 是 CIDR 子网分析结果。

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\netx\ipv4.go (1 replacements).
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/dns.go
- `old_string`: func (s *Services) ResolveDNS(ctx context.Context, domain string, types []string, provider string) (map[string]any, error) {
	name := netx.ParseDomain(domain).Domain
	if name == "" {
		return nil, resp.MissingParam("域名")
	}
	if len(types) == 0 {
		types = []string{"A"}
	}

	server, useSystem, err := dnsTarget(provider)
	if err != nil {
		return nil, err
	}
- `new_string`: func (s *Services) ResolveDNS(ctx context.Context, domain string, types []string, provider string) (map[string]any, error) {
	parsedDomain, err := netx.ParseDomain(domain)
	if err != nil {
		return nil, err
	}
	name := parsedDomain.Domain
	if name == "" {
		return nil, resp.MissingParam("域名")
	}
	if len(types) == 0 {
		types = []string{"A"}
	}

	server, useSystem, err := dnsTarget(provider)
	if er
…（已截断，原长 431 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\dns.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/dns.go
- `old_string`: func (s *Services) ResolveDomain(ctx context.Context, domain, provider string, wantIPv6 bool) (map[string]any, error) {
	name := netx.ParseDomain(domain).Domain
	if name == "" {
		return nil, resp.MissingParam("域名")
	}
	server, useSystem, err := dnsTarget(provider)
	if err != nil {
		return nil, err
	}
- `new_string`: func (s *Services) ResolveDomain(ctx context.Context, domain, provider string, wantIPv6 bool) (map[string]any, error) {
	parsedDomain, err := netx.ParseDomain(domain)
	if err != nil {
		return nil, err
	}
	name := parsedDomain.Domain
	if name == "" {
		return nil, resp.MissingParam("域名")
	}
	server, useSystem, err := dnsTarget(provider)
	if err != nil {
		return nil, err
	}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\dns.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/whois.go
- `old_string`: func (s *Services) Whois(ctx context.Context, domain string, wantRaw bool) (map[string]any, error) {
	info := netx.ParseDomain(domain)
	name := info.Domain
	if name == "" {
		return nil, resp.MissingParam("域名")
	}

	if info.IsIP {
		return s.whoisIP(ctx, name, wantRaw)
	}
- `new_string`: func (s *Services) Whois(ctx context.Context, domain string, wantRaw bool) (map[string]any, error) {
	parsedDomain, err := netx.ParseDomain(domain)
	if err != nil {
		return nil, err
	}
	name := parsedDomain.Domain
	if name == "" {
		return nil, resp.MissingParam("域名")
	}

	if parsedDomain.IsIP {
		return s.whoisIP(ctx, name, wantRaw)
	}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\whois.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/calc/index.ts
- `limit`: 70
- `offset`: 990

```
990	    },
991	  },
992	
993	  {
994	    id: 'currency-converter',
995	    name: '货币汇率换算',
996	    category: 'calc',
997	    description: '常见货币兑换换算（内置参考汇率，实时汇率由后端提供）',
998	    keywords: ['汇率', '货币', '美元', '人民币', '兑换', 'currency'],
999	    kind: 'transform',
1000	    api: { method: 'GET', path: `${CATEGORY}/currency-converter`, note: '后端对接实时汇率源（如 exchangerate.host）并缓存，返回 rate 与 updatedAt' },
1001	    fields: [
1002	      { key: 'amount', label: '金额', kind: 'number', default: 100, min: 0, colSpan: 8, required: true },
1003	      { key: 'from', label: '源币种', kind: 'select', default: 'USD', option
…（已截断，原长 3116 字符）
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/currency.go
- `content`: package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"mycloud-tools-admin/internal/num"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)

// rateResponse 对应 open.er-api.com 的返回结构，base 固定为 CNY。
type rateResponse struct {
	Result          string             `json:"result"`
	BaseCode        string             `json:"ba
…（已截断，原长 6162 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\service\currency.go The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/currency.go
- `old_string`: // rateResponse 对应 open.er-api.com 的返回结构，base 固定为 CNY。
type rateResponse struct {
	Result          string             `json:"result"`
	BaseCode        string             `json:"base_code"`
	Rates           map[string]float64 `json:"rates"`
	TimeLastUpdate  string             `json:"time_last_update_utc"`
	TimeLastUnix    int64              `json:"time_last_update_unix"`
	Documentation   string    
…（已截断，原长 489 字符）
- `new_string`: // rateResponse 对应 open.er-api.com 的返回结构，base 固定为 CNY。
type rateResponse struct {
	Result         string             `json:"result"`
	BaseCode       string             `json:"base_code"`
	Rates          map[string]float64 `json:"rates"`
	TimeLastUpdate string             `json:"time_last_update_utc"`
	TimeLastUnix   int64              `json:"time_last_update_unix"`
	ErrorType      string          
…（已截断，原长 424 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\currency.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/currency.go
- `old_string`: func upstreamHost(endpoint string) string {
	index := strings.Index(endpoint, "://")
	if index < 0 {
		return ""
	}
	rest := endpoint[index+3:]
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		rest = rest[:slash]
	}
	return rest
}

// ExchangeRateTable 供前端在需要时展示全部币种的人民币参考汇率。
func (s *Services) ExchangeRateTable() ([]map[string]any, error) {
	currencies, err := s.Store.Currencies()
	if err
…（已截断，原长 749 字符）
- `new_string`: func upstreamHost(endpoint string) string {
	index := strings.Index(endpoint, "://")
	if index < 0 {
		return ""
	}
	rest := endpoint[index+3:]
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		rest = rest[:slash]
	}
	return rest
}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\currency.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/currency.go
- `old_string`: import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"mycloud-tools-admin/internal/num"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)
- `new_string`: import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"mycloud-tools-admin/internal/num"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\currency.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/currency.go
- `old_string`: type rateResponse struct {
	Result         string             `json:"result"`
	BaseCode       string             `json:"base_code"`
	Rates          map[string]float64 `json:"rates"`
	TimeLastUpdate string             `json:"time_last_update_utc"`
	TimeLastUnix   int64              `json:"time_last_update_unix"`
	ErrorType      string             `json:"error-type"`
}
- `new_string`: type rateResponse struct {
	Result       string             `json:"result"`
	BaseCode     string             `json:"base_code"`
	Rates        map[string]float64 `json:"rates"`
	TimeLastUnix int64              `json:"time_last_update_unix"`
	ErrorType    string             `json:"error-type"`
}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\currency.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/currency.go
- `old_string`: 	if data.Result != "" && !strings.EqualFold(data.Result, "success") {
		return nil, "", time.Time{}, fmt.Errorf("上游返回 result=%s", data.Result)
	}
- `new_string`: 	if data.Result != "" && !strings.EqualFold(data.Result, "success") {
		return nil, "", time.Time{}, fmt.Errorf("上游返回 result=%s%s", data.Result, errorTypeSuffix(data.ErrorType))
	}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\currency.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/currency.go
- `old_string`: func upstreamHost(endpoint string) string {
	index := strings.Index(endpoint, "://")
- `new_string`: func upstreamHost(endpoint string) string {

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\currency.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/currency.go
- `offset`: 185

```
185	}
186	
187	func upstreamHost(endpoint string) string {
188		if index < 0 {
189			return ""
190		}
191		rest := endpoint[index+3:]
192		if slash := strings.IndexByte(rest, '/'); slash >= 0 {
193			rest = rest[:slash]
194		}
195		return rest
196	}
197	
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/currency.go
- `old_string`: func upstreamHost(endpoint string) string {
	if index < 0 {
		return ""
	}
	rest := endpoint[index+3:]
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		rest = rest[:slash]
	}
	return rest
}
- `new_string`: func upstreamHost(endpoint string) string {
	index := strings.Index(endpoint, "://")
	if index < 0 {
		return ""
	}
	rest := endpoint[index+3:]
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		rest = rest[:slash]
	}
	return rest
}

func errorTypeSuffix(errorType string) string {
	if strings.TrimSpace(errorType) == "" {
		return ""
	}
	return "，error-type=" + errorType
}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\currency.go (1 replacements).
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/crypto/index.ts
- `limit`: 80
- `offset`: 881

```
881	    },
882	  },
883	
884	  {
885	    id: 'rsa-keygen',
886	    name: 'RSA 密钥生成',
887	    category: 'crypto',
888	    description: '生成 RSA 公钥/私钥（PEM 与 JWK），支持加密与签名两种用途',
889	    keywords: ['rsa', '密钥', '公钥', '私钥', 'pem', 'jwk', 'keygen'],
890	    kind: 'generator',
891	    api: { method: 'POST', path: `${CATEGORY}/rsa-keygen`, note: '生产环境建议由后端生成并安全存储私钥' },
892	    fields: [
893	      { key: 'modulusLength', label: '密钥长度', kind: 'int', default: 2048, min: 2048, max: 4096, step: 1024, colSpan: 12 },
894	      {
895	        key: 'usage',
896	        label: '用途',
897	        kind: 'radio',
898	
…（已截断，原长 3218 字符）
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/rsa.go
- `content`: package service

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"strings"

	"mycloud-tools-admin/internal/resp"
)

// GenerateRSAKey 生成 RSA 密钥对，输出与前端 Web Crypto 本地模式一致的 PEM 与 JWK 格式。
func (s *Services) GenerateRSAKey(bits int, usage, hash string) (map[string]any, error) {
	if bits < 2048 
…（已截断，原长 3492 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\service\rsa.go The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/rsa.go
- `old_string`: 	info.Set("公钥指数", key.PublicKey.E == 0 || true == false ? "" : big.NewInt(int64(key.PublicKey.E)).String())
- `new_string`: 	info.Set("公钥指数", fmt.Sprint(key.PublicKey.E))

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\rsa.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-web/src
- `pattern`: current-timestamp
- `-n`: True
- `output_mode`: content

```
..\mycloud-tools-web\src\tools\datetime\index.ts:171:    id: 'current-timestamp',
..\mycloud-tools-web\src\tools\datetime\index.ts:178:    api: { method: 'GET', path: `${CATEGORY}/current-timestamp`, note: '返回服务器时间与本地时间差异，便于校时' },
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/datetime/index.ts
- `limit`: 75
- `offset`: 166

```
166	      }
167	    },
168	  },
169	
170	  {
171	    id: 'current-timestamp',
172	    name: '当前时间戳',
173	    category: 'datetime',
174	    description: '实时显示当前 Unix 时间戳与各种时间表示形式',
175	    keywords: ['当前时间', 'now', '实时', '时间戳'],
176	    kind: 'custom',
177	    component: CurrentTimestamp,
178	    api: { method: 'GET', path: `${CATEGORY}/current-timestamp`, note: '返回服务器时间与本地时间差异，便于校时' },
179	    fields: [],
180	    results: [],
181	    docs: '页面每秒刷新，全部在浏览器本地计算；后端接口可用于校正客户端与服务端的时间差。',
182	    run() {
183	      return { timestamp: String(Date.now()) }
184	    },
185	  },
186	
187	  {
188	    id: '
…（已截断，原长 3387 字符）
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-web/src
- `pattern`: CurrentTimestamp
- `-n`: True
- `output_mode`: files_with_matches

```
Found 1 file
..\mycloud-tools-web\src\tools\datetime\index.ts
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-web/src/tools/datetime/index.ts
- `pattern`: ^import
- `-n`: True
- `output_mode`: content

```
1:import type { ToolDefinition } from '@/core/types'
2:import { asBool, asInt, asString, asStringArray, clamp, requireString, round, ToolError } from '@/lib/common'
3:import { cronNextRuns, describeCronField, DOW_NAMES, MONTH_NAMES, parseCron } from '@/lib/cron'
4:import CurrentTimestamp from './components/CurrentTimestamp.vue'
5:import Countdown from './components/Countdown.vue'
6:import {
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/datetime/components/CurrentTimestamp.vue

```
1	<script setup lang="ts">
2	import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
3	import { ElMessage } from 'element-plus'
4	import type { ToolDefinition } from '@/core/types'
5	import type { ToolRunner } from '@/composables/useToolRunner'
6	import { copyText } from '@/lib/common'
7	import { dayjs, WEEKDAY_CN, zoneOffsetLabel } from '../lib'
8	
9	defineProps<{ tool: ToolDefinition; runner: ToolRunner }>()
10	
11	const now = ref(Date.now())
12	const paused = ref(false)
13	const frozen = ref(Date.now())
14	let timer: number | undefined
15	
16	function tick(): void {
17	  if (paused.
…（已截断，原长 5101 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/datetime/index.ts
- `limit`: 85
- `offset`: 856

```
856	          第几天: `当年第 ${birthday.dayOfYear()} 天`,
857	        },
858	      }
859	    },
860	  },
861	
862	  {
863	    id: 'holiday-lookup',
864	    name: '节假日查询',
865	    category: 'datetime',
866	    description: '查询中国法定节假日与调休安排，判断某天是否放假',
867	    keywords: ['节假日', '放假', '调休', 'holiday', '假期'],
868	    kind: 'lookup',
869	    api: { method: 'GET', path: `${CATEGORY}/holiday-lookup`, note: 'year 为空时返回当年；后端可由 SQLite 提供权威放假安排' },
870	    fields: [
871	      { key: 'year', label: '年份', kind: 'int', default: dayjs().year(), min: 2024, max: 2030 },
872	      { key: 'keyword', label: '关键词过滤', kind
…（已截断，原长 3352 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/calc/index.ts
- `limit`: 110
- `offset`: 586

```
586	        table,
587	      }
588	    },
589	  },
590	
591	  {
592	    id: 'tax-calculator',
593	    name: '个人所得税计算',
594	    category: 'calc',
595	    description: '工资薪金个税、年终奖计税与到手收入测算',
596	    keywords: ['个税', '税', '工资', '年终奖', '五险一金', 'salary'],
597	    kind: 'transform',
598	    api: { method: 'POST', path: `${CATEGORY}/tax-calculator`, note: '税率表由后端配置，便于政策调整' },
599	    fields: [
600	      { key: 'salary', label: '税前月薪（元）', kind: 'number', default: 20000, min: 0, colSpan: 8, required: true },
601	      { key: 'insurance', label: '五险一金（元/月）', kind: 'number', default: 2000, min: 0, colSpa
…（已截断，原长 5776 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/calc/index.ts
- `limit`: 45
- `offset`: 45

```
45	  { key: 'value', label: '换算结果', mono: true },
46	  { key: 'scientific', label: '科学计数', mono: true },
47	]
48	
49	interface Bracket {
50	  min: number
51	  max: number
52	  rate: number
53	  deduction: number
54	}
55	
56	/** 综合所得年度税率表（月起征点 5000 元 × 12） */
57	const ANNUAL_BRACKETS: Bracket[] = [
58	  { min: 0, max: 36000, rate: 0.03, deduction: 0 },
59	  { min: 36000, max: 144000, rate: 0.1, deduction: 2520 },
60	  { min: 144000, max: 300000, rate: 0.2, deduction: 16920 },
61	  { min: 300000, max: 420000, rate: 0.25, deduction: 31920 },
62	  { min: 420000, max: 660000, rate: 0.3, deduction: 
…（已截断，原长 1908 字符）
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/calendar.go
- `content`: package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)

// weekdayCN 与前端 datetime/lib.ts 的 WEEKDAY_CN 一致，下标即 time.Weekday()。
var weekdayCN = [...]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}

// CurrentTimestamp 返回服务器当前时间的各种表示；传入 client（毫秒时间戳）时附带校时偏差。
func (s *Services) CurrentTimestamp(clientMs int64)
…（已截断，原长 6138 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\service\calendar.go The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/calendar.go
- `old_string`: // WorkdayCheck 判断某天是否为工作日，供需要时按日期精确查询。
func (s *Services) WorkdayCheck(ctx context.Context, date string) (map[string]any, error) {
	_ = ctx
	day := parseDay(strings.TrimSpace(date))
	year := day.Year()
- `new_string`: // WorkdayCheck 判断某天是否为工作日，供需要时按日期精确查询。
func (s *Services) WorkdayCheck(date string) (map[string]any, error) {
	day := parseDay(strings.TrimSpace(date), s.Cfg.Timezone)
	year := day.Year()

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\calendar.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/calendar.go
- `old_string`: func parseDay(text string) time.Time {
	if parsed, err := time.ParseInLocation("2006-01-02", text, time.Local); err == nil {
		return parsed
	}
	return time.Now()
}
- `new_string`: func parseDay(text string, location *time.Location) time.Time {
	if parsed, err := time.ParseInLocation("2006-01-02", text, location); err == nil {
		return parsed
	}
	return time.Now().In(location)
}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\calendar.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/calendar.go
- `old_string`: 		date := parseDay(item.Date)
- `new_string`: 		date := parseDay(item.Date, today.Location())

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\calendar.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/calendar.go
- `old_string`: 	return strings.Join(parts, "、")
}

var _ = store.Holiday{}
- `new_string`: 	return strings.Join(parts, "、")
}

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\calendar.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/calendar.go
- `old_string`: import (
	"context"
	"fmt"
	"strings"
	"time"

	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)
- `new_string`: import (
	"fmt"
	"strings"
	"time"

	"mycloud-tools-admin/internal/resp"
)

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\calendar.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/tax.go
- `content`: package service

import (
	"fmt"
	"math"
	"strings"

	"mycloud-tools-admin/internal/num"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)

// taxThreshold 综合所得月度起征点，2019 年起为 5000 元。
const taxThreshold = 5000.0

// CalculateTax 计算工资薪金个税、年终奖计税与到手收入，税率表来自 SQLite，便于政策调整。
func (s *Services) CalculateTax(salary, insurance, special, bonus float64, separate bool) (map[string]an
…（已截断，原长 4962 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\service\tax.go The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/tax.go
- `old_string`: import (
	"fmt"
	"math"
	"strings"

	"mycloud-tools-admin/internal/num"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)
- `new_string`: import (
	"fmt"
	"math"

	"mycloud-tools-admin/internal/num"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\tax.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/tax.go
- `old_string`: func bracketRange(min float64, max *float64, _ int) string {
	if max == nil {
		return fmt.Sprintf("超过 %s 元", num.Format(min, 0))
	}
	return fmt.Sprintf("%s ~ %s 元", num.Format(min, 0), num.Format(*max, 0))
}

func maxPtr(value *float64, divisor float64) *float64 {
	if value == nil {
		return nil
	}
	scaled := *value / divisor
	return &scaled
}

func percent(ratio float64, digits int) string {
	re
…（已截断，原长 483 字符）
- `new_string`: func bracketRange(min float64, max *float64) string {
	if max == nil {
		return fmt.Sprintf("超过 %s 元", num.Format(min, 0))
	}
	return fmt.Sprintf("%s ~ %s 元", num.Format(min, 0), num.Format(*max, 0))
}

func maxPtr(value *float64, divisor float64) *float64 {
	if value == nil {
		return nil
	}
	scaled := *value / divisor
	return &scaled
}

func percent(ratio float64, digits int) string {
	return nu
…（已截断，原长 449 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\tax.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/service/tax.go
- `old_string`: 		rows = append(rows, map[string]any{
			"range":     bracketRange(item.Min, item.Max, 1),
			"monthly":   bracketRange(item.Min/12, maxPtr(item.Max, 12), 1),
			"rate":      percent(item.Rate, 0),
			"deduction": fmt.Sprintf("%s（年度）/ %s（月度）", num.Format(item.Deduction, 0), num.Format(monthlyDeduction, 0)),
		})
- `new_string`: 		rows = append(rows, map[string]any{
			"range":     bracketRange(item.Min, item.Max),
			"monthly":   bracketRange(item.Min/12, maxPtr(item.Max, 12)),
			"rate":      percent(item.Rate, 0),
			"deduction": fmt.Sprintf("%s（年度）/ %s（月度）", num.Format(item.Deduction, 0), num.Format(monthlyDeduction, 0)),
		})

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\service\tax.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/codec/format.ts
- `limit`: 95
- `offset`: 666

```
666	        fields: fieldTable,
667	        nextRuns: cronNextRuns(fields, count, new Date()),
668	      }
669	    },
670	  },
671	
672	  {
673	    id: 'http-status-lookup',
674	    name: 'HTTP 状态码查询',
675	    category: 'codec',
676	    description: '查询 HTTP 状态码含义，支持按码值或关键词过滤',
677	    keywords: ['http', '状态码', 'status', '404', '500'],
678	    kind: 'lookup',
679	    api: { method: 'GET', path: `${CATEGORY}/http-status-lookup`, note: 'keyword 为空时返回全部状态码' },
680	    fields: [
681	      { key: 'keyword', label: '状态码或关键词', kind: 'text', default: '', placeholder: '例如 404 或 重定向', colSpan: 24 },
682
…（已截断，原长 3426 字符）
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-web/src/tools/network/index.ts
- `pattern`: id: '(port-lookup|mac-address-lookup)'
- `-n`: True
- `output_mode`: content

```
628:    id: 'mac-address-lookup',
790:    id: 'port-lookup',
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/network/index.ts
- `limit`: 70
- `offset`: 626

```
626	
627	  {
628	    id: 'mac-address-lookup',
629	    name: 'MAC 地址查询',
630	    category: 'network',
631	    description: 'MAC 地址格式校验与转换，识别厂商前缀与地址属性',
632	    keywords: ['mac', '物理地址', 'oui', '厂商', '网卡'],
633	    kind: 'transform',
634	    api: { method: 'GET', path: `${CATEGORY}/mac-address-lookup`, note: '后端持有完整 IEEE OUI 库，可返回准确厂商' },
635	    fields: [
636	      {
637	        key: 'mode',
638	        label: '操作',
639	        kind: 'radio',
640	        default: 'lookup',
641	        colSpan: 12,
642	        options: [
643	          { label: '查询/转换', value: 'lookup' },
644	          { label: 
…（已截断，原长 3764 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/network/index.ts
- `limit`: 30
- `offset`: 695

```
695	          NIC部分: clean.slice(6),
696	          '单播/组播': (firstByte & 0x01) === 0 ? '单播地址' : '组播地址',
697	          '全局/本地': (firstByte & 0x02) === 0 ? '全球唯一（OUI 分配）' : '本地管理地址',
698	          广播地址: clean === 'FFFFFFFFFFFF' ? '是' : '否',
699	          十进制: String(bytes.reduce((acc, byte) => acc * 256 + byte, 0)),
700	          EUI64格式: eui64Groups.join(':'),
701	          IPv6链路本地: `fe80::${eui64Groups.slice(4).join(':')}`,
702	        },
703	      }
704	    },
705	  },
706	
707	  {
708	    id: 'subnet-calculator',
709	    name: '子网掩码计算',
710	    category: 'network',
711	    description: 'CID
…（已截断，原长 1444 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-web/src/tools/network/index.ts
- `limit`: 62
- `offset`: 788

```
788	
789	  {
790	    id: 'port-lookup',
791	    name: '端口查询',
792	    category: 'network',
793	    description: '常见端口用途查询，支持按端口号、服务名或关键词搜索',
794	    keywords: ['端口', 'port', '服务', '443', '3306', '查询'],
795	    kind: 'lookup',
796	    api: { method: 'GET', path: `${CATEGORY}/port-lookup`, note: '后端持有完整 IANA 端口注册表' },
797	    fields: [
798	      { key: 'keyword', label: '端口号或关键词', kind: 'text', default: '', placeholder: '例如 443、mysql、redis', colSpan: 16 },
799	      {
800	        key: 'range',
801	        label: '范围',
802	        kind: 'radio',
803	        default: 'all',
804	        colSpan: 8,
…（已截断，原长 2584 字符）
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-web/src
- `pattern`: kind === 'table'|ResultTable|asTable
- `glob`: *.vue
- `-n`: True
- `head_limit`: 30
- `output_mode`: content

```
..\mycloud-tools-web\src\components\tool\ResultRenderer.vue:89:        v-else-if="field.kind === 'table'"
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-web/src/components/tool/ResultRenderer.vue
- `pattern`: table|rows|columns
- `-n`: True
- `context`: 6
- `output_mode`: content

```
16-})
17-
18-const emptyText = computed(() => props.field.emptyText ?? '暂无结果')
19-const copyable = computed(() => props.field.copyable !== false && !isEmpty.value)
20-const plainText = computed(() => stringifyResult(props.value))
21-
22:const rows = computed<Record<string, unknown>[]>(() =>
23-  Array.isArray(props.value)
24-    ? (props.value as Record<string, unknown>[]).filter(
25-        (row) => typeof row === 'object' && row !== null,
26-      )
27-    : [],
28-)
--
82-      <div
83-        v-else-if="field.kind === 'html'"
84-        class="ct-prose max-h-[520px] overflow-auto rounded-[
…（已截断，原长 1578 字符）
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/handler/handler.go

```
1	package handler
2	
3	import (
4		"github.com/gin-gonic/gin"
5	
6		"mycloud-tools-admin/internal/config"
7		"mycloud-tools-admin/internal/param"
8		"mycloud-tools-admin/internal/resp"
9		"mycloud-tools-admin/internal/service"
10	)
11	
12	// Action 是一次工具接口的处理逻辑：入参已统一收敛成 param.Values，
13	// 返回的 data 会被包进 {code, message, data} 信封。
14	type Action func(c *gin.Context, values param.Values) (any, error)
15	
16	// API 汇集全部接口的依赖。
17	type API struct {
18		Cfg *config.Config
19		Svc *service.Services
20	}
21	
22	func New(cfg *config.Config, svc *service.Services) *API {
23		return &API{Cfg: cfg, Svc: sv
…（已截断，原长 1355 字符）
```

**🔧 Grep**  `status=completed`
- `path`: D:/code/mycloud-tools-admin/internal/param/values.go
- `pattern`: ^func 
- `-n`: True
- `output_mode`: content

```
28:func FromQuery(c *gin.Context) Values {
42:func FromJSON(c *gin.Context) (Values, error) {
61:func (v Values) String(key string, def string) string {
89:func (v Values) Float(key string, def float64) float64 {
129:func (v Values) Int(key string, def int) int {
134:func (v Values) ClampInt(key string, def, min, max int) int {
139:func (v Values) ClampFloat(key string, def, min, max float64) float64 {
144:func (v Values) Bool(key string, def bool) bool {
176:func (v Values) StringSlice(key string, def []string) []string {
208:func (v Values) Require(key, label string) (string, error) {
217:fu
…（已截断，原长 752 字符）
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/handler/health.go
- `content`: package handler

import (
	"fmt"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
	"mycloud-tools-admin/internal/resp"
)

// Version 由构建时 -ldflags 注入，未注入时为 dev。
var Version = "dev"

var startedAt = time.Now()

// Health 供前端设置页的「测试后端连接」使用，必须返回 status = "ok"。
func (a *API) Health(c *gin.Context, _ param.Values) (any, error) {
	now := a.Svc.Now()

	data := gin.H{
…（已截断，原长 2075 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\handler\health.go The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/handler/health.go
- `old_string`: // Health 供前端设置页的「测试后端连接」使用，必须返回 status = "ok"。
func (a *API) Health(c *gin.Context, _ param.Values) (any, error) {
	now := a.Svc.Now()

	data := gin.H{
		"status":   "ok",
		"service":  "mycloud-tools-admin",
		"version":  Version,
		"time":     now.Format("2006-01-02 15:04:05"),
		"iso":      now.Format("2006-01-02T15:04:05-07:00"),
		"timezone": a.Cfg.Timezone.String(),
		"uptime":   formatUpti
…（已截断，原长 1386 字符）
- `new_string`: // Health 供前端设置页的「测试后端连接」使用，必须返回 status = "ok"。
func (a *API) Health(c *gin.Context, _ param.Values) (any, error) {
	now := a.Svc.Now()

	return gin.H{
		"status":   "ok",
		"service":  "mycloud-tools-admin",
		"version":  Version,
		"time":     now.Format("2006-01-02 15:04:05"),
		"iso":      now.Format("2006-01-02T15:04:05-07:00"),
		"timestamp": now.UnixMilli(),
		"timezone": a.Cfg.Timezone.Str
…（已截断，原长 1143 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\handler\health.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/handler/health.go
- `old_string`: 	return gin.H{
		"status":   "ok",
		"service":  "mycloud-tools-admin",
		"version":  Version,
		"time":     now.Format("2006-01-02 15:04:05"),
		"iso":      now.Format("2006-01-02T15:04:05-07:00"),
		"timestamp": now.UnixMilli(),
		"timezone": a.Cfg.Timezone.String(),
		"uptime":   formatUptime(time.Since(startedAt)),
		"go":       runtime.Version(),
		"db":       a.databaseStatus(),
		"endpoints
…（已截断，原长 424 字符）
- `new_string`: 	return gin.H{
		"status":    "ok",
		"service":   "mycloud-tools-admin",
		"version":   Version,
		"time":      now.Format("2006-01-02 15:04:05"),
		"iso":       now.Format("2006-01-02T15:04:05-07:00"),
		"timestamp": now.UnixMilli(),
		"timezone":  a.Cfg.Timezone.String(),
		"uptime":    formatUptime(time.Since(startedAt)),
		"go":        runtime.Version(),
		"listen":    a.Cfg.Addr,
		"db":    
…（已截断，原长 433 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\handler\health.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Read**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/store.go

```
1	package store
2	
3	import (
4		"database/sql"
5		"fmt"
6		"os"
7		"path/filepath"
8	
9		_ "modernc.org/sqlite"
10	
11		"mycloud-tools-admin/internal/config"
12	)
13	
14	// Store 封装 SQLite 连接。SQLite 单写入者的特性下把连接池限制为 1，
15	// 避免并发写触发 SQLITE_BUSY，读取压力对这个工具站来说可以忽略。
16	type Store struct {
17		db  *sql.DB
18		cfg *config.Config
19	}
20	
21	const schema = `
22	CREATE TABLE IF NOT EXISTS schema_meta (
23		key   TEXT PRIMARY KEY,
24		value TEXT NOT NULL
25	);
26	
27	CREATE TABLE IF NOT EXISTS oui_vendor (
28		prefix     TEXT PRIMARY KEY,
29		vendor     TEXT NOT NULL,
30		source     TEXT NOT NULL DEFAU
…（已截断，原长 4806 字符）
```

**🔧 Edit**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/store/store.go
- `old_string`: func (s *Store) count(table string) (int, error) {
	var total int
	err := s.db.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM %s`, table)).Scan(&total)
	return total, err
}
- `new_string`: func (s *Store) count(table string) (int, error) {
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
}

// TableCounts 返回各基础数据表的
…（已截断，原长 716 字符）

```
Successfully modified file: D:\code\mycloud-tools-admin\internal\store\store.go (1 replacements). The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=completed`
- `file_path`: D:/code/mycloud-tools-admin/internal/handler/codec.go
- `content`: package handler

import (
	"strings"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
	"mycloud-tools-admin/internal/resp"
)

// HTTPStatusLookup 查询 HTTP 状态码，keyword 为空时返回全部。
func (a *API) HTTPStatusLookup(_ *gin.Context, values param.Values) (any, error) {
	keyword := strings.TrimSpace(strings.ToLower(values.String("keyword", "")))
	rows, err := a.Svc.Store.SearchHTTPStatus(key
…（已截断，原长 1333 字符）

```
File created successfully at: D:\code\mycloud-tools-admin\internal\handler\codec.go The file state is current in your context; no need to read it back.
```

**🔧 Write**  `status=failed`


---
