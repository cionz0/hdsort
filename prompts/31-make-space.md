# Prompt 31 — Make space in the selected folder

Read `docs/use-cases.md` (UC-2), `docs/architecture.md` (Review window), and `prompts/30-largest-files.md`.

Prompt 30 is already in effect. The selected directory's compare pane lists up to 20 readable files, largest first, and Trash on one file removes it at once. This prompt replaces that list. It does not add a second list of oldest files. A row does not call Trash by itself.

## Outcome

When a directory is selected, the compare pane shows one list titled "Make space". A file is eligible when it is a readable file under that directory, including nested files, and it is not size 0, not inside a kept originals folder, and not a member of an exact or similar group. Nothing in the list is preselected. The owner marks a row with "Delete". That records a delete decision for the file's cleaned absolute path. "Delete" toggles: clicking it again clears the mark and removes that decision. The file stays on disk until Apply. Apply is the existing Apply: it trashes every marked Make space path together with the duplicate plan, then a successful Apply scans the same folder again. Dry run reports the marked paths and does not trash them. Apply does not write a library entry for a trashed Make space file. A marked path inside a kept originals folder is still refused, and nothing is trashed.

A Make space file is the only copy of its content. The owner's mark confirms that one file, so Apply does not ask the last-copy question again for that path. A duplicate set keeps the existing last-copy warning. The button that trashes the selected directory still does not scan and is not Apply.

Each eligible file has a reference instant:

1. Last opened, when the scan recorded a time the file was opened. A non-zero access time from stat is not that record, and it stays absent.
2. Otherwise the modification time, when the scan has one. A file the walk lists has a modification time.
3. Otherwise the creation time, when the scan recorded a birth time. A zero birth time stays absent.

When none of the three is present, the file has no reference instant. Absence is a distinct state, not the zero time.

The owner sets how many files to show. That count is `k` and it starts at 20. The owner sets a minimum size in bytes and a minimum age as a duration. Both start at zero, and zero does not remove files. The owner picks one order: "Default", "Cleanup", or "Space". The pane starts on Default.

Build the list in this order:

1. Drop every file smaller than the minimum size.
2. Among files that have a reference instant, drop those whose instant is later than `now` minus the minimum age. A file with no reference instant is not dropped by the age filter.
3. Order the files that have a reference instant:
   - Default: older instant first. The same instant orders the larger size first, then the cleaned path.
   - Cleanup: older instant first. The same instant orders the cleaned path. Size does not change this order.
   - Space: larger size first, then the cleaned path. The instant does not change this order.
4. Keep the first `k` of that order. When fewer than `k` remain, append files with no reference instant that passed the size filter, larger size first, then the cleaned path, until the list reaches `k`. When both groups together are shorter than `k`, the list is shorter.

A row shows `DisplayPath`, `FormatSize`, and "Delete". A dated row also shows the reference kind and the instant: "Opened", "Modified", or "Created". An undated row shows "Unknown". The age comparison uses a clock the caller supplies. "Delete" starts clear. A second click turns it off.

## Acceptance tests

Use a temporary directory for Trash. Do not open a window. Pass last-opened, modification, and creation times into the use case. Do not call the operating system to invent a last-opened time.

- `TestAcceptance_ReferenceDatePrefersOpenedThenModifiedThenCreated`: a last-opened time wins over a later modification time. With last-opened absent, the modification time wins over an earlier creation time. With last-opened and modification absent, the creation time is the reference. With all three absent, the file is undated.
- `TestAcceptance_MakeSpaceDefaultOrdersOldestThenLargest`: an older small file is listed before a newer large file. Two files with the same instant list the larger one first.
- `TestAcceptance_MakeSpaceCleanupBreaksTiesByPath`: two files with the same instant list the earlier cleaned path first, even when that file is smaller.
- `TestAcceptance_MakeSpaceSpaceOrdersBySize`: a newer large file is listed before an older small file.
- `TestAcceptance_MakeSpaceAgeFilterKeepsUndatedFiles`: a minimum size drops a smaller dated file. A minimum age drops a dated file that is too recent. An undated file larger than the minimum size stays eligible.
- `TestAcceptance_MakeSpaceFillsToKFromUndated`: `k` is 2, one dated file passes, and two undated files pass the size filter. The list is the dated file, then the larger undated file. With `k` equal to 1 and two dated files, the list is only the first dated file.
- `TestAcceptance_MakeSpaceMarkWaitsForApply`: marking a listed file records a delete decision and leaves the file on disk. Apply removes that file, leaves an unmarked sibling on disk, and does not write a library entry for the removed file. Apply does not ask for a last-copy confirmation for the marked file. Clicking Delete again before Apply clears the decision and leaves the file on disk.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Replace the largest-files wording in the UC-2 prose and in the review-window sequence with this list. The sequence shows the owner marking Delete, then Apply moving the marked files. An unmarked file stays. The scan stores a modification time as it does now, stores a creation time when the platform reports a non-zero birth time, and stores last-opened only from a record that the file was opened. Do not treat stat's access time as last-opened.
