# Prompt 32 — Suggest empty files and empty folders

Read `docs/use-cases.md` (UC-2), `prompts/26-empty-files-are-not-duplicates.md`, and `prompts/31-oldest-files.md`.

Prompt 31 is already in effect. A file of size 0 is in the scan and is not a duplicate. The selected directory's compare pane lists the largest files and the oldest files. Those lists leave out size 0.

## Outcome

Under those lists, add every file of size 0 under the selected directory, and every empty directory under it. A directory is empty when it has no child directory and the walk returned nothing inside it. The parent of an empty directory is not empty. A file row uses the prompt 30 Trash action. A directory row uses the existing trash-folder action, and on success the window scans the same folder again so the list matches the disk. The button on the selected directory itself still does not scan.

## Acceptance tests

Use a temporary directory. Do not open a window.

- `TestAcceptance_EmptyFilesAreSuggested`: `empty.txt` of size 0 and `note.txt` with bytes. The empty-file list contains only `empty.txt`.
- `TestAcceptance_EmptyDirectoryIsSuggested`: `vacant/` has no children. `parent/vacant/` makes `vacant` empty and `parent` not empty. `holds/` contains `a.txt` and is absent.
- `TestAcceptance_TrashEmptyFileRemovesIt`: trashing the empty file removes it from disk and from the next listing.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the UC-2 sentence. Do not treat a directory that only contains a skipped symlink as empty.
