#!/usr/bin/env python3
"""把 assets/dict-*.json 分片合并成内置词表 assets/dict.json（供 go:embed 使用）。

词表在仓库里按分片存放，便于 PR 只改一小块；构建前后都由本脚本合并。
用法：python3 scripts/merge-dict.py
"""
import collections
import glob
import json
import os
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
PARTS = sorted(glob.glob(os.path.join(ROOT, "assets", "dict-*.json")))
OUT = os.path.join(ROOT, "assets", "dict.json")


def main() -> int:
    if not PARTS:
        print("没有找到 assets/dict-*.json 分片", file=sys.stderr)
        return 1

    merged = collections.OrderedDict()
    for part in PARTS:
        with open(part, encoding="utf8") as f:
            merged.update(json.load(f, object_pairs_hook=collections.OrderedDict))

    with open(OUT, "w", encoding="utf8") as f:
        json.dump(merged, f, ensure_ascii=False, indent=2)

    print("词表分片合并：%d 片 → %d 条 → %s" % (len(PARTS), len(merged), os.path.relpath(OUT, ROOT)))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
