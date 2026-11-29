# Implementation plan — Notebook API delete + search

## 1. Scope

Backend-only increment on the existing in-memory Go service:
- delete note by id;
- search notes by case-insensitive substring;
- tighten POST validation (trim/blank);
- contract tests for errors/content-type/method.

No UI, DB, auth, mobile, DS.

## 2. Current state

`main.go`:
- `Note{ID,Text}`; `Store` with mutex, next id, slice.
- `List()`, `Add(text)`.
- `/healthz`, `/api/notes` GET/POST.
- POST rejects `""` but not whitespace; no delete/search.

`main_test.go`: lifecycle + `TestCreateRequiresText` (baseline).

## 3. Target design

### Store

Add:
```go
func (s *Store) Delete(id int) bool
func (s *Store) Search(q string) []Note
```
- Delete under mutex; remove matching id; return false if absent.
- Search lowercases q and text; empty q returns List().
- ID never reused.

### Handler

Route parsing:
- `GET /api/notes` → list/search (`q`).
- `POST /api/notes` → create.
- `DELETE /api/notes/{id}` → delete.
- other methods on `/api/notes` → 405.
- invalid id → 400.
- unknown id → 404.
- content-type JSON for all non-204 responses; error envelope `{"error":"..."}`.

Path parsing must not use `strings.TrimPrefix` blindly; parse exact prefix and reject empty/extra slash.

### Error envelope

All API errors: `application/json`, body `{"error":"<code>"}`.
204: no body, no content-type requirement.

## 4. Files

- `main.go` — Store.Delete/Search, handler routes, helpers.
- `main_test.go` — tests AC-1…AC-8:
  - `TestCreateRequiresText` (exists)
  - `TestDeleteNote`
  - `TestDeleteUnknown`
  - `TestDeleteInvalidID`
  - `TestSearchCaseInsensitive`
  - `TestSearchEmptyReturnsAll`
  - `TestContentType`
  - `TestMethodNotAllowed`
  - existing `TestNotesLifecycle`
- `path1.project.json`, `path1.ui.json` — project contract.
- `audit/fault-catalog/api.yaml`, `audit/invariants.yaml` — detector contour.
- `audit/canaries/seeds/*` — baseline canaries.
- `Dockerfile`, `deploy/stand.sh`.
- feature docs.

## 5. Implementation order

1. Add `Delete`/`Search` to Store with unit tests (pure).
2. Extend handler route switch; keep GET/POST behavior.
3. Add error helpers; ensure JSON content-type.
4. Add tests AC-2…AC-8.
5. `go test ./...`, `go test -race ./...`, `go vet ./...`.
6. Update fault catalog/invariants if new high risk; re-check canary seeds after
   implementation (health/text anchors may move), and run seed→FAIL / clean→PASS.
7. Commit; push `stage/notebook-zero`.

## 6. API details

### DELETE /api/notes/{id}

- parse id with `strconv.Atoi`; invalid → 400 `{"error":"invalid id"}`.
- `Store.Delete(id)` false → 404 `{"error":"note not found"}`.
- true → 204.

### GET /api/notes?q=

- `q := r.URL.Query().Get("q")`; `Store.Search(q)`.
- `Search("")` → all.
- Lowercase via `strings.ToLower`; Unicode aware for Cyrillic.
- Return `[]` not `null`: `List`/`Search` must return non-nil empty slice.
  Existing `List` returns `make([]Note,0)` for empty? `make(len=0)` non-nil; good.

### POST /api/notes

- decode; reject decode error/blank after trim; 400.
- store trimmed text; 201.
- content-type JSON before WriteHeader.

## 7. Tests (AC mapping)

| AC | Test |
|---|---|
| AC-1 | TestNotesLifecycle |
| AC-2 | TestCreateRequiresText |
| AC-3 | TestDeleteNote |
| AC-4 | TestDeleteUnknown, TestDeleteInvalidID |
| AC-5 | TestSearchCaseInsensitive, TestSearchEmptyReturnsAll |
| AC-6 | TestContentType, TestMethodNotAllowed |
| AC-7 | `go test -race ./...` |
| AC-8 | TestNotesLifecycle health |

## 7.1. Health identity (s20b/s20c blocker)

`/healthz` must return JSON:
```json
{"status":"ok","service":"notebook","build_ref":"<40hex>","commit":"<40hex>","image_digest":"sha256:<64hex>"}
```
- `buildRef`/`imageDigest` are package vars set via Docker `-ldflags`.
- `TestHealthzIdentity` covers full ids; `TestNotesLifecycle` covers status.
- Dockerfile accepts `BUILD_REF`/`IMAGE_DIGEST`; `.dockerignore` excludes git/data.
- `api-health` canary injects an early `/healthz` 500 before the mux; detector
  `TestNotesLifecycle` must fail.

## 7.2. Canon deliverables (not to be forgotten)

- s06: `invariants[]` + `audit/invariants.yaml` (cmd: refs).
- s07: `intent-trace.json`, `intent-brief.md`.
- s10: `{feature_id}/change-definition` via `orc_registry_put`.
- s13: archd `{feature_id}/plan.md`.
- s14: `spec/core.md`, `openapi/modules/*.yaml`, `spec/contract-matrix.md`.
- s17: `coverage-audit.json`, `fault-verdicts.json`.
- s22b: `red-team-review.json` + `fault-verdicts.json`; s22c: `code-review.json`.
- s24: `regression.json` (`applicable:false`, backend-only).
- Backend s20c: NA evidence/report; `gate-e2e-preview` PASS-NA, no fake
  preview-verdict.

## 7.3. Canaries after implementation

After s20 changes `main.go`, re-run both canary seeds. If an anchor moves, update
the seed to target a stable helper/route, not a brittle exact line. A canary that
produces a compile error instead of a logical detector failure is invalid.

## 7.4. Reviewer/commit contract

- s22b commits `red-team-review.json` + `fault-verdicts.json`; s22c commits
  `code-review.json`.
- `result.commit` and `evaluated_sha` are full 40hex; artifact path is explicit.
- Reviewer registration uses admin break-glass or a scoped
  `reviewer_registrar` capability; do not remove the 403 authz.

## 7.5. Lease

s19 lease TTL is 120m; renew before s20b/s24 if needed. `gate-stand-leased` must
see an active lease at s20 and s24.

## 8. Canaries / invariants

Existing high baseline:
- API-HEALTH — seed breaks `/healthz`; detector `TestNotesLifecycle` fails.
- API-TEXT-REQUIRED — seed removes blank check; detector `TestCreateRequiresText` fails.
Feature risks (medium):
- delete no-op/not-found, search case, content-type, method.
After implementation, wire medium tests into catalog; do not mark high without a canary/invariant.

## 9. Gates

- `go test ./...` / `-race` / `go vet`.
- `golangci-lint` if available.
- `canary-run` 2/2.
- `fault-catalog-exec` (DSN file present; app doesn't use DB).
- `catalog-invariants` high covered.
- s22b red-team + s22c code-review independent.
- s24 owner.

## 10. Rollback

- Revert feature commit; image digest pinned per stand; re-deploy previous digest.
- No DB migration.
- No DNS/TLS changes.

## 11. Risks

- Route parsing bug → 404/400; tests.
- Search Unicode/empty → tests.
- Concurrency delete/list → race test.
- Error content-type → tests.
- Catalog high entries without invariant → preflight catches.

## 12. Definition of done

- AC-1…AC-8 tests green; race green.
- Canaries/invariants/catalog green.
- s22b/s22c accepted; s24 accepted.
- Report with evidence; no fake gates.
