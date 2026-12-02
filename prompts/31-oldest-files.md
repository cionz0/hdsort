# Prompt 31 — Suggest the oldest files

Read `docs/use-cases.md` (UC-2) and `prompts/30-largest-files.md`.

Prompt 30 is already in effect. The selected directory's compare pane lists up to 20 of the largest files and can trash one of them.

## Outcome

Under that list, add a second list of up to 20 readable files under the same directory, oldest modification time first. A tie breaks by cleaned path. The same exclusions apply: size 0, a kept originals folder, and a member of an exact or similar group. A file may appear in both lists. The row shows `DisplayPath`, `FormatSize`, the modification time, and "Trash". Trash behaves as in prompt 30.

## Acceptance tests

Do not open a window.

- `TestAcceptance_OldestFilesAreTheTwentyEarliest`: 21 files with modification times one minute apart. The list has the 20 earliest and omits the newest.
- `TestAcceptance_OldestFileMayAlsoBeLargest`: one old large file is in both lists.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the UC-2 sentence that describes the largest-file list.
