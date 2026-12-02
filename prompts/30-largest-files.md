# Prompt 30 — Suggest the largest files

Read `docs/use-cases.md` (UC-2), `docs/architecture.md` (Review window), and `prompts/29-originals-folder.md`.

Prompt 29 is already in effect. Selecting a directory offers to trash that directory. The only per-file delete suggestions are the ones inside a duplicate group.

## Outcome

When a directory is selected, the compare pane lists up to 20 readable files under it, including nested files, largest first. A tie breaks by cleaned path. The row shows `DisplayPath` and `FormatSize`, and a button labeled "Trash". Leave out a file whose size is 0, a file inside a kept originals folder, and a file that is already a member of an exact or similar group. Fewer than 20 files shows all of them.

"Trash" calls the Trash port once with that file's cleaned absolute path. It does not write the library and it is not Apply. On success the window scans the same folder again, as a successful Apply does. The selected-folder button "Trash {name} and its contents" stays as it is and still does not scan.

## Acceptance tests

Use a temporary directory and the real Trash port only through the use case's trasher. Do not open a window.

- `TestAcceptance_LargestFilesAreTheTwentyBiggest`: 21 files of increasing size under the selected directory. The list has 20 paths, the largest first, and the 1-byte file is absent.
- `TestAcceptance_LargestFilesSkipGroupedAndOriginals`: a duplicate pair, an empty file, a file inside a kept originals folder, and one unique 100-byte file. The list contains only the unique file.
- `TestAcceptance_TrashLargestFileRemovesIt`: trashing the listed file removes it from disk, does not write the library, and a second listing no longer contains it.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Add this list to the UC-2 prose and to the review-window sequence. Do not add the oldest, empty, or temporary sections in this prompt.
