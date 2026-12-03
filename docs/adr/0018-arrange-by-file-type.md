# ADR 0018: Arrange the selected folder by file type

- Status: Accepted
- Date: 2026-12-03

## Context

ADR-0005 makes layout a Strategy and ships `DefaultLayout`, which proposes no moves. It says a later strategy needs its own ADR before it can propose a move, and that a move still waits for confirmation. The owner wants the readable files under the selected directory gathered by type, without a trash.

## Decision

`DefaultLayout` still returns no moves. The owner asks for a by-type arrangement of one selected directory. The strategy proposes a move for each readable file under that directory whose extension matches, without regard to case.

| Extensions | Directory |
| --- | --- |
| `.jpg` `.jpeg` `.png` `.gif` `.heic` `.heif` `.webp` `.tif` `.tiff` | `Images` |
| `.mp4` `.mov` `.m4v` `.avi` `.mkv` | `Videos` |
| `.mp3` `.m4a` `.aac` `.flac` `.wav` `.aiff` | `Audio` |
| `.pdf` `.txt` `.md` `.rtf` | `Documents` |
| `.zip` `.tar` `.gz` `.tgz` `.7z` `.rar` | `Archives` |

The destination directory is directly under the scan root. The destination file name is the source base name. Any other extension is not proposed. A file already in that directory is not proposed. A file inside a kept originals folder is not proposed. When the destination path is already proposed, or already exists on disk, that file is not proposed.

A proposal is unconfirmed. Confirming one move does not run it. Apply renames the confirmed moves and no others. This strategy does not trash files.

## Consequences

- A scan that the owner does not arrange still has an empty move list.
- Two files with the same base name do not both move into the type directory.
- A file whose extension is not in the table stays where it is.
