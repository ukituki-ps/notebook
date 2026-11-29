#!/usr/bin/env python3
"""Canary seed: allow an empty/blank note text.

The detector is TestCreateRequiresText; on the clean tree it passes, after this
seed it must fail (detector catches the regression).
"""
from pathlib import Path
import sys

root = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
p = root / "main.go"
s = p.read_text(encoding="utf-8")
old = "if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Text) == \"\" {"
new = "if err := json.NewDecoder(r.Body).Decode(&req); err != nil {"
if old not in s:
    raise SystemExit("seed: validation pattern not found in main.go")
p.write_text(s.replace(old, new, 1), encoding="utf-8")
