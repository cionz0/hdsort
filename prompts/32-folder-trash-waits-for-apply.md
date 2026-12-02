# Prompt 32 — Trash the selected folder on Apply

Read `docs/use-cases.md` (UC-2), `docs/architecture.md` (Review window), `docs/adr/0014-trash-selected-folder.md`, and `prompts/31-make-space.md`.

Prompt 31 is already in effect. Delete on a Make space row records a decision and Apply trashes that file. The button labeled "Trash {name} and its contents" still calls Trash immediately. It is not Apply, and it does not scan.

## Outcome

That button toggles a mark for the selected directory. The first click records a delete decision for its cleaned absolute path. The second click clears that decision. The directory stays on disk until Apply. While the mark is on, the button is accent. While it is clear, the button is quiet. The label stays "Trash {name} and its contents".

Apply is the existing Apply. It calls the Trash port once with that directory, as prompt 20 does. It does not walk the tree and does not unlink. It does not also trash a file path inside that directory. A sibling outside the directory stays. Dry run reports the marked directory and does not trash it. A successful Apply scans the same folder again. The button click does not scan.

A directory outside the scan root is refused, and nothing is recorded. A kept originals folder, a directory inside one, and a directory that contains one are refused, and nothing is recorded. Apply still refuses a plan that would trash one of those, and nothing is trashed.

The mark confirms the directory. Apply does not ask the last-copy question again for a path inside it. A last-copy group that is not inside a marked directory still needs the existing confirmation. Apply does not write a library entry for a file inside the trashed directory.

`TrashFolder` still moves a directory when a test calls it. The window does not call it on the click.

## Acceptance tests

Use a temporary directory. Do not open a window.

- `TestAcceptance_FolderMarkWaitsForApply`: marking `a/` records a delete decision and leaves `a/keep.txt` on disk. Apply removes `a/` and leaves `c/other.txt`. Apply does not ask for a last-copy confirmation for `a/keep.txt`. Clicking the button again before Apply clears the decision and leaves `a/` on disk. Dry run reports `a/` and leaves it on disk.
- `TestAcceptance_FolderMarkRefusesOriginals`: marking a kept originals folder, its parent, or a directory inside it returns an error, records nothing, and leaves the tree in place.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the UC-2 prose and the review-window sequence. The click marks the folder. Apply moves it. An unmarked folder stays. Update the accent sentence: the trash-folder button is accent only while the mark is on. Do not change the originals refusal or the rule that a folder outside the scan root is refused.
