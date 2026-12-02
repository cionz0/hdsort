# Prompt 29 — Keep a folder of originals

Read `docs/architecture.md` (Keeper policy), `docs/adr/0004-trash-before-index-commit.md`, `docs/adr/0014-trash-selected-folder.md`, `docs/use-cases.md` (UC-2 and UC-4), and `prompts/28-folder-size-in-the-outline.md`.

Prompt 28 is already in effect. `DefaultKeeper` ranks a library survivor, then a plain name, then a newer modification time. Apply trashes the recommendation's other copies. Selecting a directory offers to trash that directory and its contents.

## Outcome

Add a new ADR. It does not replace `DefaultKeeper` and it does not change ADR-0004. After the recommendation is ranked, every path inside a kept folder is removed from the trash list. A group whose every member is inside a kept folder has no delete suggestion. Apply rejects a plan that still trashes such a path, and nothing is trashed. The trash-folder action refuses when the selected directory is a kept folder, is inside one, or contains one.

The owner marks the selected directory from the compare pane:

- "Keep for this scan" stores the cleaned absolute path on the session. A new scan drops it.
- "Remember as originals" stores that path in the SQLite library. Later scans load it until the owner removes it.
- "Stop keeping this folder" clears both the session mark and the library row for that path.

A remembered path still applies when the scan root is a different folder. The mark is the cleaned absolute path. Renaming or moving the directory does not move the mark.

## Acceptance tests

Use a temporary directory and a temporary SQLite library. Do not open a window.

- `TestAcceptance_OriginalsFolderIsNotTrashed`: two copies of the same bytes, one inside `originals/` and one outside. The outside copy is the delete suggestion. The copy inside `originals/` is not. Apply trashes only the outside copy.
- `TestAcceptance_RememberedOriginalsSurviveANewScan`: remember `originals/`, close the session, scan again, and the delete suggestion is still only the outside copy.
- `TestAcceptance_ScanOnlyOriginalsReset`: mark `originals/` for this scan only, scan again, and both copies are eligible as before.
- `TestAcceptance_TrashFolderRefusesOriginals`: the trash-folder action on `originals/`, on its parent, and on a directory inside it returns an error and leaves the tree in place.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the keeper paragraph, UC-2, and UC-4. The window strings are the three labels above.
