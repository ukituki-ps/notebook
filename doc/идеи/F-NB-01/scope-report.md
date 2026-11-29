# Scope report — F-NB-01 Notebook API delete + search

## Verdict

Small backend increment on `main.go` and `main_test.go`; no DB, auth, UI, mobile or design changes.

## In scope

- `Store.Delete(id)` and `Store.Search(q)` under the existing mutex.
- `DELETE /api/notes/{id}`: 204 / 404 / 400 JSON envelope.
- `GET /api/notes?q=`: case-insensitive substring; empty q = all.
- Replace `http.Error` for API paths with a JSON error helper.
- Tests: delete, unknown/invalid id, search case/special chars, content-type, method, concurrency, empty array.
- Re-anchor canary seeds after s20; add medium fault-catalog entries only with executable tests.

## Non-goals

Persistence, auth, multi-user, UI, design system, mobile, pagination, sorting, tags, editing, rate limiting, push to primary.

## Risks / constraints

- Base `5dc45152`; work branch `stage/notebook-zero`; full 40hex commit required on accept.
- Existing API errors are `text/plain`; the JSON helper must fix 400/404/405.
- `/api/notes/{id}` routing semantics must be pinned; no accidental ServeMux 301/405 drift.
- Canary seeds target lines s20 will rewrite; re-anchor with clean→PASS, seed→FAIL (assertion, not compile error).
- Medium catalog entries must not be added before their tests exist.
