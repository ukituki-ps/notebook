#!/usr/bin/env python3
"""Canary seed: make /healthz return 500 while keeping the mux compiled.

The detector is TestNotesLifecycle; on the clean tree it passes, after this
seed it must fail with a real test failure (not a compile error).
"""
from pathlib import Path
import sys

root = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
p = root / "main.go"
s = p.read_text(encoding="utf-8")
old = '''	return mux
}'''
new = '''	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		mux.ServeHTTP(w, r)
	})
}'''
if old not in s:
    raise SystemExit("seed: handler return anchor not found in main.go")
p.write_text(s.replace(old, new, 1), encoding="utf-8")
