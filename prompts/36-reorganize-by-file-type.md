# Prompt 36 — Reorganize the selected folder by file type

Read `docs/adr/0005-layout-proposals-stay-inside-the-scan-root.md`, `docs/use-cases.md` (UC-5), `internal/domain/layout.go`, and `prompts/35-files-that-do-not-open.md`.

Prompt 35 is already in effect. `DefaultLayout` proposes no moves. A move is a `LayoutMove` inside the scan root, and Apply runs it only after `Confirmed` is set. ADR-0005 says a strategy other than the default needs its own ADR. Deletion waits for Apply.

## Outcome

Add that ADR. `DefaultLayout` still returns no moves. The owner asks, for the selected directory, for a by-type arrangement of the readable files under it. The proposal list replaces nothing until the owner confirms one move. Apply then runs the confirmed moves and no others. This prompt does not trash files.

The destination directory is directly under the scan root. The extension is compared without regard to case.

| Extensions | Directory |
| --- | --- |
| `.jpg` `.jpeg` `.png` `.gif` `.heic` `.heif` `.webp` `.tif` `.tiff` | `Images` |
| `.mp4` `.mov` `.m4v` `.avi` `.mkv` | `Videos` |
| `.mp3` `.m4a` `.aac` `.flac` `.wav` `.aiff` | `Audio` |
| `.pdf` `.txt` `.md` `.rtf` | `Documents` |
| `.zip` `.tar` `.gz` `.tgz` `.7z` `.rar` | `Archives` |

Any other extension is not proposed. A file already in that directory is not proposed. A file inside a kept originals folder is not proposed. When the destination path already exists, that file is not proposed. The destination file name is the source base name.

## Acceptance tests

Use a temporary directory. Do not open a window. Call the strategy, confirm one move, and Apply with the existing move path.

- `TestAcceptance_ByTypeProposesImagesFolder`: `scan/trip/photo.JPG` proposes `scan/Images/photo.JPG`. `scan/Images/already.png` proposes nothing. `scan/trip/notes.xyz` proposes nothing.
- `TestAcceptance_ByTypeSkipsOriginalsAndCollisions`: a file inside a kept originals folder is absent. A second `photo.jpg` is absent when `Images/photo.jpg` is already proposed or already on disk.
- `TestAcceptance_UnconfirmedMoveDoesNotRun`: Apply without confirmation leaves `trip/photo.JPG` in place. After confirmation, Apply moves it and leaves an unconfirmed sibling in place.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update UC-5. The default strategy still proposes no moves. The window control label is "Arrange by type".
