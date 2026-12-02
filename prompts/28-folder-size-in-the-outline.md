# Prompt 28 — Show each folder's size in the outline

Read `docs/architecture.md` (Review window), `docs/use-cases.md` (UC-2), `internal/app/outline.go`, and `prompts/27-broken-symlinks.md`.

Prompt 27 is already in effect. `Outline` returns a directory node with its name and depth. The window draws that name and does not draw a size.

## Outcome

A directory node carries two sums, both including nested directories. The kept sum is the size of the readable files the scan kept. The total sum is the size of every regular file on disk under that directory, including system metadata the walk does not hash or list. A symlink is not a regular file: it is in neither sum, and its target is not added. The window draws the two sums beside the directory name with `FormatSize`, the same human-readable form the review already uses for a file (`39 KB`, not a raw byte count). The text is `FormatSize(kept)/FormatSize(total)`, for example `15 B/23 B` or `1.5 MB/2.0 MB`. A directory with nothing on disk shows `0 B/0 B`. A set row does not gain a size. System metadata stays out of the file list and out of every group.

## Acceptance tests

Do not open a window.

- `TestAcceptance_OutlineSumsFolderSize`: a scan root holds `a.txt` of 10 bytes, `sub/b.txt` of 5 bytes, `.DS_Store` of 7 bytes, and `sub/.DS_Store` of 1 byte. The root node is 15 kept and 23 total, and its label is `15 B/23 B`. `sub` is 5 kept and 6 total, and its label is `5 B/6 B`. Neither `.DS_Store` is in the file list.
- `TestAcceptance_FolderSizeLabelUsesHumanUnits`: 1_572_864 kept and 2_097_152 total render as `1.5 MB/2.0 MB`, not as the raw byte counts.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the outline sentence in the architecture and in UC-2. Do not change folder trash.
