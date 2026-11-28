# -*- coding: utf-8 -*-
"""把 Qoder 本地会话导出为可读 Markdown（只读访问 Qoder 数据库）。"""
import sqlite3, os, json, datetime, sys

DB = os.path.expandvars(r"%APPDATA%\com.qodercn.app.stable\main.sqlite")
OUT = r"D:\code\mycloud-tools-admin\.workbuddy\imported\qoder-session-a84482f2.md"

RESP_LIMIT = 600     # 工具返回截断长度
THINK_LIMIT = 0      # thinking 不导出


def ts(ms):
    try:
        return datetime.datetime.fromtimestamp(int(ms) / 1000).strftime("%Y-%m-%d %H:%M:%S")
    except Exception:
        return str(ms)


def clip(s, n):
    if s is None:
        return ""
    s = str(s)
    if len(s) <= n:
        return s
    return s[:n] + f"\n…（已截断，原长 {len(s)} 字符）"


def tool_block(t):
    name = t.get("name", "?")
    inp = t.get("input") or {}
    lines = [f"**🔧 {name}**  `status={t.get('status')}`"]
    # 挑关键字段
    key_order = ["command", "description", "file_path", "path", "pattern", "query",
                 "old_string", "new_string", "content", "url", "todos", "glob", "prompt"]
    shown = []
    for k in key_order:
        if k in inp and inp[k]:
            v = inp[k]
            if isinstance(v, (dict, list)):
                v = json.dumps(v, ensure_ascii=False)
            shown.append(f"- `{k}`: {clip(v, 400)}")
    for k, v in inp.items():
        if k in key_order:
            continue
        if isinstance(v, (dict, list)):
            v = json.dumps(v, ensure_ascii=False)
        shown.append(f"- `{k}`: {clip(v, 300)}")
    lines.extend(shown)
    resp = t.get("response")
    if resp:
        lines.append("")
        lines.append("```")
        lines.append(clip(resp, RESP_LIMIT))
        lines.append("```")
    return "\n".join(lines)


def export():
    con = sqlite3.connect(f"file:{DB}?mode=ro", uri=True, timeout=10)
    con.row_factory = sqlite3.Row
    cur = con.cursor()
    sid = "a84482f2-18dd-4031-b5cb-e116d8866667"
    s = cur.execute("select * from chat_sessions where session_id=?", (sid,)).fetchone()
    rows = cur.execute(
        "select * from chat_session_messages where session_id=? order by sequence", (sid,)
    ).fetchall()

    out = []
    out.append("# Qoder 会话导出：查看工作区项目")
    out.append("")
    out.append(f"- 会话 ID：`{sid}`")
    out.append(f"- 标题：{s['title']}")
    out.append(f"- 工作目录：`{s['cwd']}`")
    out.append(f"- 模型：{s['model']}　权限模式：{s['permission_mode']}")
    out.append(f"- 创建：{ts(s['created_at'])}　最后更新：{ts(s['updated_at'])}")
    out.append(f"- 消息数：{len(rows)}")
    out.append("")
    out.append("> 由 Qoder 本地数据库 main.sqlite 只读导出；hook/thinking 类噪点已省略，工具返回超过 600 字符已截断。")
    out.append("\n---\n")

    turn = 0
    for r in rows:
        try:
            payload = json.loads(r["payload_json"])
        except Exception:
            payload = {}
        role = r["role"]
        parts = payload.get("parts") or []

        if role == "system":
            continue

        if role == "user":
            turn += 1
            out.append(f"## 第 {turn} 轮 · 用户　`{ts(r['created_at'])}`")
            out.append("")
            for a in payload.get("attachments") or []:
                out.append(f"- 📎 附件：`{a.get('name')}` → `{a.get('path')}`（{a.get('size')} bytes）")
            for p in parts:
                if p.get("type") == "text":
                    out.append(p.get("text", "").strip())
                    out.append("")
            if payload.get("attachments"):
                out.append("")
            continue

        if role == "assistant":
            out.append(f"### 助手　`status={r['status']}`　耗时 {round((payload.get('durationMs') or 0)/1000)}s　回合 {((payload.get('turnMetrics') or {}).get('turnCount'))}")
            out.append("")
            if r["status"] == "interrupted":
                out.append("> ⚠️ 该回复被中断，未执行完。")
                out.append("")
            for p in parts:
                t = p.get("type")
                if t == "text":
                    txt = (p.get("text") or "").strip()
                    if txt:
                        out.append(txt)
                        out.append("")
                elif t == "tool":
                    out.append(tool_block(p.get("tool") or {}))
                    out.append("")
                elif t == "contextCompression":
                    out.append(f"> 🗜 上下文压缩（status={p.get('status')}）")
                    out.append("")
                elif t == "thinking" and THINK_LIMIT:
                    txt = (p.get("text") or "").strip()
                    if txt:
                        out.append(f"<details><summary>思考</summary>\n\n{clip(txt, THINK_LIMIT)}\n\n</details>")
                        out.append("")
            out.append("\n---\n")

    text = "\n".join(out)
    with open(OUT, "w", encoding="utf-8") as f:
        f.write(text)
    print("written:", OUT)
    print("chars:", len(text))
    print("turns:", turn)


if __name__ == "__main__":
    export()
