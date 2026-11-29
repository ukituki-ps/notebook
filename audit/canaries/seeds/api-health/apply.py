#!/usr/bin/env python3
"""Canary seed: make /healthz return 500 before normal routing.

The detector is TestNotesLifecycle; on the clean tree it passes, after this
seed it must fail (detector catches the broken health endpoint).
"""
from pathlib import Path
import sys

root = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
p = root / "main.go"
s = p.read_text(encoding="utf-8")
old = '''func handler(s *Store) http.Handler {
	mux := http.NewServeMux()'''
new = '''func handler(s *Store) http.Handler {
	if r.URL.Path == "/healthz" {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	mux := http.NewServeMux()'''
if old not in s:
    raise SystemExit("seed: handler anchor not found in main.go")
p.write_text(s.replace(old, new, 1), encoding="utf-8")
