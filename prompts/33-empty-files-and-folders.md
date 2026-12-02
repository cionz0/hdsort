# Prompt 33 — Suggest empty files and empty folders

Read `docs/use-cases.md` (UC-2), `prompts/26-empty-files-are-not-duplicates.md`, `prompts/31-make-space.md`, and `prompts/32-folder-trash-waits-for-apply.md`.

Prompt 32 is already in effect. A file of size 0 is in the scan and is not a duplicate. The selected directory's compare pane shows the Make space list. That list leaves out size 0. Deletion waits for Apply.

## Outcome

Under the Make space list, add every file of size 0 under the selected directory, and every empty directory under it. A directory is empty when it has no child directory and the walk returned nothing inside it. The parent of an empty directory is not empty. A directory that only contains a skipped symlink is not empty.

A file row uses the Make space "Delete" control. The first click records a delete decision. The second click clears it. The file stays on disk until Apply. An empty file is the only copy of its content, so the mark confirms it and Apply does not ask the last-copy question again for that path.

A directory row uses the folder mark from prompt 32. The click does not call Trash. Apply moves that directory once.

## Acceptance tests

Use a temporary directory. Do not open a window.

- `TestAcceptance_EmptyFilesAreSuggested`: `empty.txt` of size 0 and `note.txt` with bytes. The empty-file list contains only `empty.txt`.
- `TestAcceptance_EmptyDirectoryIsSuggested`: `vacant/` has no children. `parent/vacant/` makes `vacant` empty and `parent` not empty. `holds/` contains `a.txt` and is absent.
- `TestAcceptance_EmptyFileMarkWaitsForApply`: marking `empty.txt` leaves it on disk. Apply removes it. Clicking Delete again before Apply leaves it on disk.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the UC-2 sentence. Do not treat a directory that only contains a skipped symlink as empty.
