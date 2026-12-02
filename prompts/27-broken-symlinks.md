# Prompt 27 — Report a broken symlink

Read `docs/architecture.md` (Walk rules), `docs/use-cases.md` (UC-1), `internal/adapters/filesystem/walk.go`, and `prompts/26-empty-files-are-not-duplicates.md`.

Prompt 26 is already in effect. The walk does not follow a symlink. It lists the symlink on the session with reason `symlink` and the destination string. It does not say whether that destination exists.

## Outcome

Resolve a relative destination against the directory that contains the link. When `os.Stat` of that path returns `os.ErrNotExist`, list the link with reason `broken-symlink` and keep the destination string. Any other stat error stays reason `symlink`. Do not follow the link and do not hash it. Listing it does not delete it.

## Acceptance tests

Use a temporary directory and the real walker. Do not open a window.

- `TestAcceptance_BrokenSymlinkIsReported`: a link to `missing.txt`, which is not on disk, is in the skipped list with reason `broken-symlink` and destination `missing.txt`. It is not in the file list.
- `TestAcceptance_ExistingSymlinkStaysASymlink`: a link to a real file stays reason `symlink`. The real file is hashed.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Add `broken-symlink` to the walk-rules list and to the UC-1 sentence. Do not trash the link.
