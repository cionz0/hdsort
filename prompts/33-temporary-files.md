# Prompt 33 — Suggest temporary files

Read `docs/use-cases.md` (UC-2), `prompts/25-ignore-system-metadata.md`, and `prompts/32-empty-files-and-folders.md`.

Prompt 32 is already in effect. Editor leftovers stay in the walk. Prompt 25 names `notes~`, `.notes.swp`, and `dist` as names that are still hashed. The selected directory's compare pane shows the Make space list and suggests empty files and empty folders.

## Outcome

Under those lists, add each regular file under the selected directory whose base name matches, without regard to case:

- ends with `~`
- ends with `.tmp` or `.temp`
- ends with `.swp` or `.swo`
- starts with `~$`

`dist` does not match. A matching file stays in the scan and can still be a duplicate. The row shows `DisplayPath` and "Trash". Trash behaves as in prompt 30. A file inside a kept originals folder is omitted.

## Acceptance tests

Use a temporary directory. Do not open a window.

- `TestAcceptance_TemporaryNamesAreSuggested`: `notes~`, `.notes.swp`, `draft.tmp`, and `~$lock.docx` are listed. `dist/file.txt` and `keep.txt` are not.
- `TestAcceptance_TrashTemporaryFileRemovesIt`: trashing `notes~` removes it from disk and from the next listing.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the UC-2 sentence. Do not add these names to the system-metadata skip list.
