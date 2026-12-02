# Prompt 26 — Empty files are not duplicates

Read `docs/architecture.md` (content identity and exact groups), `docs/use-cases.md` (UC-1), `internal/domain/group.go`, and `prompts/03-identify-and-group.md`.

Prompt 25 is already in effect. Every readable file is hashed, including a file whose size is 0. `GroupExact` puts every shared content ID of two or more files into one exact group. Empty files share one content ID, so they become one group.

## Outcome

A file whose size is 0 stays in the scan's file list and keeps its content ID. It is not a member of an exact group or a similar group. Two empty files do not form a group. Two non-empty files with the same bytes still do.

## Acceptance tests

Use a temporary directory and the real scan. Do not open a window.

- `TestAcceptance_EmptyFilesAreNotAnExactGroup`: two empty files and two copies of `photo.jpg` with the same bytes. The scan has one exact group, and its members are the two photos. Both empty files are in the file list, each with a content ID, and neither is in an exact group or a similar group.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Do not add a suggestion list in this prompt. Update the exact-group sentence so a size of 0 is not a group member.
