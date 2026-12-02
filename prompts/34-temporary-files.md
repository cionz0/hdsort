# Prompt 34 — Suggest temporary files

Read `docs/use-cases.md` (UC-2), `prompts/25-ignore-system-metadata.md`, and `prompts/33-empty-files-and-folders.md`.

Prompt 33 is already in effect. Editor leftovers stay in the walk. Prompt 25 names `notes~`, `.notes.swp`, and `dist` as names that are still hashed. The selected directory's compare pane shows the Make space list and suggests empty files and empty folders. Deletion waits for Apply.

## Outcome

Under those lists, add each regular file under the selected directory whose base name matches, without regard to case:

- ends with `~`
- ends with `.tmp` or `.temp`
- ends with `.swp` or `.swo`
- starts with `~$`

`dist` does not match. A matching file stays in the scan and can still be a duplicate. The row shows `DisplayPath` and "Delete". "Delete" toggles a delete decision, as in prompt 31. The file stays on disk until Apply. A file inside a kept originals folder is omitted. When the file is the only copy of its content, the mark confirms it. When it is a member of an exact or similar group, the existing last-copy warning still applies.

## Acceptance tests

Use a temporary directory. Do not open a window.

- `TestAcceptance_TemporaryNamesAreSuggested`: `notes~`, `.notes.swp`, `draft.tmp`, and `~$lock.docx` are listed. `dist/file.txt` and `keep.txt` are not.
- `TestAcceptance_TemporaryMarkWaitsForApply`: marking `notes~` leaves it on disk. Apply removes it. Clicking Delete again before Apply leaves it on disk.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the UC-2 sentence. Do not add these names to the system-metadata skip list.
