#!/usr/bin/env python
# -*- coding: utf-8 -*-
"""后端接口冒烟测试：逐个调用 18 个已实现接口，校验 code=0 与 data 的顶层 key。

用法：
    python scripts/smoke_test.py                  # 默认 http://127.0.0.1:9020/api/v1
    python scripts/smoke_test.py http://host:9020/api/v1

校验依据是前端 src/tools/*/index.ts 中各工具的 results 声明：
后端 data 的顶层 key 必须能对上，前端才渲染得出来。
"""

import json
import sys
import time
import urllib.parse
import urllib.request

BASE = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:9020/api/v1"

# (名称, 方法, 路径, 参数, 期望的 data 顶层 key, 是否需要外网)
CASES = [
    ("health", "GET", "/health", {}, {"status"}, False),
    ("http-status-lookup", "GET", "/codec/http-status-lookup", {"keyword": "404"}, {"table"}, False),
    ("mime-lookup", "GET", "/codec/mime-lookup", {"keyword": "png"}, {"table"}, False),
    ("current-timestamp", "GET", "/datetime/current-timestamp", {}, {"timestamp"}, False),
    ("holiday-lookup", "GET", "/datetime/holiday-lookup", {"year": 2026}, {"table", "summary"}, False),
    ("currency-converter", "GET", "/calc/currency-converter", {"amount": 100, "from": "USD", "to": "CNY"}, {"result", "info", "table"}, True),
    ("tax-calculator", "POST", "/calc/tax-calculator", {"salary": 20000, "insurance": 2000, "special": 2000, "bonus": 0}, {"summary", "bonusDetail", "brackets"}, False),
    ("rsa-keygen", "POST", "/crypto/rsa-keygen", {"modulusLength": 2048, "usage": "encrypt"}, {"publicKey", "privateKey", "jwk", "info"}, False),
    ("ip-lookup", "GET", "/network/ip-lookup", {"ip": "8.8.8.8", "remote": False}, {"address", "info", "geo"}, False),
    ("ipv6-lookup", "GET", "/network/ipv6-lookup", {"input": "2001:db8::1", "prefix": 64}, {"result", "groups", "info"}, False),
    ("mac-address-lookup", "GET", "/network/mac-address-lookup", {"mode": "lookup", "input": "00:0C:29:1A:2B:3C"}, {"list", "info"}, False),
    ("port-lookup", "GET", "/network/port-lookup", {"keyword": "443"}, {"table", "stats"}, False),
    ("user-agent-parse", "POST", "/network/user-agent-parse", {"useCurrent": False, "ua": "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1"}, {"summary", "raw"}, False),
    ("dns-lookup", "GET", "/network/dns-lookup", {"domain": "example.com", "types": "A"}, {"table", "status"}, True),
    ("domain-resolve", "GET", "/network/domain-resolve", {"domain": "example.com", "ipv6": False}, {"ips", "chain", "detail"}, True),
    ("whois-lookup", "GET", "/network/whois-lookup", {"domain": "baidu.com"}, {"info", "events", "rawJson"}, True),
    ("ping-test", "POST", "/network/ping-test", {"target": "www.baidu.com", "count": 2, "interval": 200, "timeout": 2000}, {"summary", "table", "note"}, True),
    ("http-header-lookup", "GET", "/network/http-header-lookup", {"url": "https://example.com"}, {"summary", "table", "note"}, True),
    ("ssl-cert-check", "GET", "/network/ssl-cert-check", {"url": "https://www.baidu.com", "timeout": 8000}, {"summary", "checklist", "note"}, True),
]


def call(method, path, params):
    url = BASE + path
    if method == "GET":
        if params:
            url += "?" + urllib.parse.urlencode(params, doseq=True)
        request = urllib.request.Request(url, method="GET")
    else:
        body = json.dumps(params).encode("utf-8")
        request = urllib.request.Request(url, data=body, method=method)
        request.add_header("Content-Type", "application/json;charset=UTF-8")
    request.add_header("X-Client", "cloudtools-web")
    started = time.time()
    with urllib.request.urlopen(request, timeout=60) as response:
        payload = json.loads(response.read().decode("utf-8"))
    return payload, round((time.time() - started) * 1000)


def main():
    passed, failed = 0, []
    for name, method, path, params, expected, need_net in CASES:
        tag = "网络" if need_net else "本地"
        try:
            payload, cost = call(method, path, params)
        except Exception as error:  # noqa: BLE001
            failed.append((name, f"请求异常：{error}"))
            print(f"[FAIL] {name:<22} {tag}  请求异常：{error}")
            continue

        if payload.get("code") != 0:
            failed.append((name, f"code={payload.get('code')} message={payload.get('message')}"))
            print(f"[FAIL] {name:<22} {tag}  code={payload.get('code')} {payload.get('message')}")
            continue

        data = payload.get("data") or {}
        missing = expected - set(data.keys())
        if missing:
            failed.append((name, f"缺少 key {sorted(missing)}"))
            print(f"[FAIL] {name:<22} {tag}  缺少 key {sorted(missing)}，实际 {sorted(data.keys())}")
            continue

        passed += 1
        print(f"[ OK ] {name:<22} {tag}  {cost:>6} ms  keys={sorted(data.keys())}")

    print("-" * 78)
    print(f"通过 {passed} / {len(CASES)}，失败 {len(failed)}")
    for name, reason in failed:
        print(f"  - {name}: {reason}")
    return 0 if not failed else 1


if __name__ == "__main__":
    sys.exit(main())
