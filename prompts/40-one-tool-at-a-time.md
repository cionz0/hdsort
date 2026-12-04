# Prompt 40 — One tool at a time

Read `docs/architecture.md` (the review window), `docs/use-cases.md` (UC-2), and `prompts/39-about-popup.md`.

Prompt 39 is already in effect. After a scan the review stacks the folder outline, the folder actions, Make space, Empty, Temporary, Does not open, and Arrange by type in one pane. A duplicate set’s columns appear only when that set is selected. About stays its own window. Apply is still the only action that trashes or renames. Similar groups still suggest no deletion. A last copy still needs confirmation.

## Outcome

The review window has a tool rail and one tool’s results. The rail lists, in this order, `Duplicates`, `Similar`, `Make space`, `Empty`, `Temporary`, `Does not open`, and `Arrange by type`. After a scan, `Duplicates` is the selected tool. Choosing another tool shows only that tool. Switching tools does not clear a mark, a confirmed move, or an originals choice.

`Duplicates` lists every exact group in the scan. `Similar` lists every similar group and still suggests no deletion. The other five tools apply to one selected directory. That directory starts as the scan root. Those tools show the directory’s name and its kept/total size, then the directories under the scan so the owner can select another one. They also show `Trash this folder and everything inside it`, `Keep for this scan`, `Remember as originals`, and `Stop keeping this folder`. `Duplicates` and `Similar` do not show that directory list or those folder actions.

`Compare` on a group covers that tool’s list with the copies of the group. It does not open a window. `Back` uncovers the list and does not change a mark. On `Similar`, the covered view still has no delete suggestion.

`Dry run` and `Apply` stay on the review window’s action row. They still consider every mark, including marks made in a tool that is not showing. Nothing is removed until `Apply`. A successful `Apply` still scans the same folder again.

Do not add a module. Do not add a pattern. Leave ADR-0013 and ADR-0019 Accepted.

## Acceptance tests

Do not open a window.

- `TestAcceptance_ReviewShowsOneTool`: the tool catalog is the seven names above, in that order. `Duplicates` and `Similar` are not directory tools. The other five are. The catalog does not include a second name for the same job.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the review-window sentence and the UC-2 sequence so the owner picks one tool, and `Compare` covers that tool’s list. The outline’s kept/total size stays on the selected directory inside a directory tool. DefaultLayout, deletion, and the license text stay as they are.
