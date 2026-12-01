# Prompt 24 — Rescan after Apply

Read `docs/architecture.md` (Review window, Sessions and apply), `docs/use-cases.md` (UC-1, UC-4), and `prompts/23-shown-choice-is-a-decision.md`.

Prompt 23 is already in effect: Apply and Dry run record the Keep or Delete a radio is showing. When Apply succeeds, the window shows the note `Applied.` and leaves the old outline and the old compare pane in place.

## Outcome

A successful Apply starts a new scan of the same chosen folder. The owner is not asked to pick the folder again. The scan uses the exact-only setting that is checked now. The progress row shows that scan, with paths relative to the scan root.

While the scan runs, the outline and the compare pane drop the previous review. When the scan finishes, both show the new result. A file that Apply trashed is gone. A set that still has duplicates is listed again, with a fresh suggestion and no carried-over decisions. If nothing remains a duplicate, the compare pane says that there are no duplicate files.

Apply has not finished while a last-copy warning is still unconfirmed, so that wait does not start a scan. A failed Apply does not start a scan: the error stays in the note and the previous review stays. Dry run does not start a scan. Trashing a selected folder does not start a scan.

## Acceptance tests

Use a temporary directory and the Freedesktop trash adapter. Do not open a window.

- `TestAcceptance_ScanAfterApplyDropsTrashedCopies`: an exact group recommends one keeper and one delete. Apply trashes the delete. A scan of the same root then produces a review that does not list the trashed path. The keeper is still on disk.
- `TestAcceptance_FailedApplyDoesNotReplaceTheReview`: Apply stops because Trash returns an error. The session stays open, the duplicate is still on disk, and the review rows from before that call are unchanged.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Do not change DefaultKeeper, the similar-group delete rule, Open, the last-copy warning, or the release archive names. Update the Review window prose, the UC-4 prose, and both sequence diagrams in the same change. The scan that follows Apply is the same scan as Start scan.
