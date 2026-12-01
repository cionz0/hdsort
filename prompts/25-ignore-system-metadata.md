# Prompt 25 — Ignore system metadata

Read `docs/architecture.md` (Walk rules), `docs/use-cases.md` (UC-1), and `prompts/03-identify-and-group.md`.

Prompt 03 is already in effect: the walk does not follow symlinks, skips directories named `.git` or `node_modules`, skips the hdsort data directory, and reports symlinks and dataless placeholders on the session. Every other regular file is hashed, including Finder and Windows metadata.

## Outcome

The walk compares the base name without regard to case. A matching file is not returned, not hashed, and not listed as skipped. A matching directory is not entered, the same way `.git` is not entered. A hidden file that is not on this list, such as `.env`, is still walked.

Files:

- `.DS_Store`
- `.localized`
- `Icon` followed by a carriage return (U+000D)
- a name that begins with `._`
- `.com.apple.timemachine.donotpresent`
- `Thumbs.db`, `ehthumbs.db`, `ehthumbs_vista.db`
- `desktop.ini`
- `.directory`

Directories:

- `__MACOSX`
- `.Spotlight-V100`
- `.fseventsd`
- `.Trashes`
- `.Trash`
- `.Trash-` followed by digits only, such as `.Trash-1000`
- `.TemporaryItems`
- `.DocumentRevisions-V100`
- `.apdisk`
- `$RECYCLE.BIN`
- `System Volume Information`

Editor leftovers and build directories stay in the walk. Examples that stay: `notes~`, `.notes.swp`, `dist`.

## Acceptance tests

Use a temporary directory and the real filesystem walker. Do not open a window.

- `TestAcceptance_SystemMetadataIsNotHashed`: a folder holds two identical photos, a `.DS_Store`, a `thumbs.db`, a `desktop.ini`, and a file named `._photo.jpg`. The scan groups the two photos. None of the metadata names appear in the files, the groups, or the skipped list.
- `TestAcceptance_SystemMetadataDirectoriesAreNotEntered`: a file inside `__MACOSX` and a file inside `.Trash-1000` are absent from the scan. A file inside a directory named `.Trash-notes` is still present.
- `TestAcceptance_OtherHiddenFilesAreStillHashed`: a file named `.env` is hashed. Two identical `.env` files form an exact group.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Do not change DefaultKeeper, the similar-group delete rule, Open, the last-copy warning, the rescan after Apply, or the release archive names. Add these names to the walk-rules list and to the UC-1 sentence. The sequence line that returns readable files does not include these names.
