#!/usr/bin/env python3
"""抓取 Capy 官方商店（https://capy.ai/explore）的插件/技能简介并生成词表。

- 抓取公开商店页面里的 listing（kind/displayName/description）
- 只翻译 description 整句；displayName 是品牌/插件名，保持英文
- 与内置词表对比，只翻译缺少的描述；已有译文保持不变
- 结果写入 assets/dict-explore.json

用法：python3 scripts/fetch-explore.py
"""
import glob
import json
import os
import re
import subprocess
import sys
import time
import urllib.parse

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
URL = os.environ.get("CAPY_EXPLORE_URL", "https://capy.ai/explore")
OUT = os.path.join(ROOT, "assets", "dict-explore.json")

LISTING_RE = re.compile(
    r'kind:"(?P<kind>[a-z]+)",source:"[^"]*",slug:"[^"]*",displayName:"(?P<name>(?:[^"\\]|\\.)*)",description:"(?P<desc>(?:[^"\\]|\\.)*)"'
)


def fetch(url: str) -> str:
    try:
        out = subprocess.run(
            ["curl", "-sSL", "--max-time", "30", "-A", "Mozilla/5.0", url],
            check=True, capture_output=True,
        ).stdout.decode("utf8", "ignore")
        if out:
            return out
    except Exception:
        pass
    import urllib.request

    req = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
    with urllib.request.urlopen(req, timeout=30) as resp:
        return resp.read().decode("utf8", "ignore")


def js_unescape(s: str) -> str:
    try:
        return json.loads('"' + s.replace("\\'", "'") + '"')
    except Exception:
        return s


def extract_listings(html: str):
    seen = {}
    for m in LISTING_RE.finditer(html):
        desc = js_unescape(m.group("desc")).strip()
        if desc and desc not in seen:
            seen[desc] = {"kind": m.group("kind"), "name": js_unescape(m.group("name"))}
    return seen


def load_dict(path: str):
    if not os.path.exists(path):
        return {}
    with open(path, encoding="utf8") as f:
        return json.load(f)


def translate_batch(lines):
    q = "\n".join(lines)
    url = (
        "https://translate.googleapis.com/translate_a/single?client=gtx&sl=en&tl=zh-CN&dt=t&q="
        + urllib.parse.quote(q)
    )
    raw = subprocess.run(
        ["curl", "-sS", "--max-time", "25", url], check=True, capture_output=True
    ).stdout.decode("utf8", "ignore")
    data = json.loads(raw)
    return "".join(seg[0] for seg in data[0])


def translate_missing(todo):
    result = {}
    batch = 25
    for i in range(0, len(todo), batch):
        chunk = todo[i:i + batch]
        try:
            out = translate_batch(chunk)
            parts = out.split("\n")
            if len(parts) == len(chunk):
                for src, dst in zip(chunk, parts):
                    result[src] = dst.strip()
            else:
                for src in chunk:
                    result[src] = translate_batch([src]).strip()
        except Exception as exc:
            print(f"翻译失败（{i}）: {exc}", file=sys.stderr)
        time.sleep(0.05)
    return result


def main() -> int:
    html = fetch(URL)
    listings = extract_listings(html)
    if not listings:
        print("没有从商店页面解析到 listing；页面结构可能已变更", file=sys.stderr)
        return 1

    print(f"商店 listing：{len(listings)} 条")
    existing = load_dict(OUT)
    todo = [d for d in listings if d not in existing or not existing[d].strip()]
    print(f"需要翻译的新描述：{len(todo)} 条")
    if todo:
        existing.update(translate_missing(todo))

    # 只保留仍在上架的描述，避免插件下架后残留脏词条
    final = {d: existing[d] for d in sorted(listings) if existing.get(d, "").strip()}

    with open(OUT, "w", encoding="utf8") as f:
        json.dump(final, f, ensure_ascii=False, indent=2)
        f.write("\n")
    print(f"已更新 {os.path.relpath(OUT, ROOT)}：{len(final)} 条（新增 {len(todo)} 条）")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
