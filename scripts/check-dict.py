#!/usr/bin/env python3
"""校验合并后的词表：非空、全字符串、无空译文。"""
import json
import sys

path = sys.argv[1] if len(sys.argv) > 1 else "assets/dict.json"
with open(path, encoding="utf-8") as f:
    d = json.load(f)

if not isinstance(d, dict) or not d:
    sys.exit("词表为空或不是 JSON 对象")

bad = [k for k, v in d.items() if not isinstance(v, str) or not v.strip()]
if bad:
    sys.exit(f"存在空译文或非字符串译文：{bad[:5]}")

print(f"词表 OK：{len(d)} 条")
