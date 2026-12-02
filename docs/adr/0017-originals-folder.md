# ADR 0017: A folder of originals is not emptied

- Status: Accepted
- Date: 2026-12-02

## Context

The owner has a folder of files that should survive cleanup. ADR-0004 still trashes confirmed deletes before it updates the library, and `DefaultKeeper` still ranks a library survivor, then a plain name, then a newer modification time. Those rules do not know that one directory is the source the owner wants to keep.

## Decision

`DefaultKeeper` is unchanged. ADR-0004 is unchanged. After the rank, a kept originals folder is applied to the recommendation.

A path inside a kept folder is removed from the trash list. When at least one member of an exact group is inside a kept folder and at least one member is outside it, the keeper is a member inside the kept folder: the ranked keeper when it is already inside, otherwise the first member inside, in member order. The delete suggestion is the members outside the kept folder. The reason code stays the one `DefaultKeeper` produced. When `DefaultKeeper` produced none, the reason code is `plain_name`. When every member is inside a kept folder, the group has no delete suggestion.

Apply rejects a plan that still trashes a path inside a kept folder, and it does not call Trash. The trash-folder action refuses when the selected directory is a kept folder, is inside one, or contains one. Nothing is moved.

The owner marks the selected directory in one of two ways. "Keep for this scan" stores the cleaned absolute path on the session. A new scan drops it. "Remember as originals" stores that path in the SQLite library. Later scans load it until "Stop keeping this folder" removes the session mark and the library row. The mark is the cleaned absolute path. Renaming or moving the directory does not move the mark. A remembered path applies even when the scan root is a different folder.

## Consequences

- A copy outside the kept folder can still be the delete suggestion.
- A file inside the kept folder can still be the keeper.
- Undo of a refused trash is unnecessary: the tree stays where it was.
