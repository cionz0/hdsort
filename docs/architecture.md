# Architecture

hdsort is a local program that scans a folder, finds duplicate files, asks the user before deleting anything, and records the files they kept. Later scans compare new folders with that record.

The skeleton, the domain model, content identity, the keeper policy, the SQLite library, apply, similar groups, and the native review window exist. Decisions are in `docs/adr/`. Patterns are the ones cited in `docs/patterns.md`.

## System context

One person uses hdsort on the computer where the files already are. Cloud copies participate only when a sync client has placed them on a local path. hdsort does not call a cloud provider API.

```mermaid
flowchart LR
  owner[Person: file owner]
  hdsort[hdsort]
  disk[Local and synced folders]
  trash[Operating system Trash]
  owner -->|chooses a folder and confirms each delete or move| hdsort
  hdsort -->|reads metadata and bytes| disk
  hdsort -->|moves confirmed duplicates| trash
```

## Containers

The native review window is drawn by the Go process (ADR-0013). SQLite is the memory of survivors and of in-progress sessions.

```mermaid
flowchart LR
  owner[File owner]
  process["hdsort process with native review window"]
  sqlite[(SQLite library and sessions)]
  disk[Filesystem]
  trash[OS Trash]
  owner -->|chooses a folder and confirms each delete or move| process
  process --> sqlite
  process --> disk
  process --> trash
```

The process does not listen. About reads the latest GitHub release for this repository and opens that page in the browser only after the owner clicks Download (ADR-0019). A scan does not open a browser. A tag `vMAJOR.MINOR.PATCH` builds one binary for each of `darwin/amd64`, `darwin/arm64`, `linux/amd64`, `linux/arm64`, and `windows/amd64`, with cgo enabled, on a runner of that operating system (ADR-0012). The binary’s version is that tag. The publish job then deletes every GitHub Release older than the two newest. The git tags stay. The macOS archive contains `hdsort.app` with that icon. The Windows executable embeds the same icon. The Linux archive carries the icon next to a desktop entry.

## Components

Ports and Adapters: the use cases sit in the middle, the native window drives them, and filesystem, hasher, SQLite, and Trash are driven adapters. The Dependency Rule puts `internal/domain` at the center. `cmd/hdsort` is the only composition root.

```mermaid
flowchart TB
  subgraph driving [Driving adapter]
    window[Native review window]
  end
  subgraph core [Application core]
    app[Use cases in internal/app]
    domain[Policies in internal/domain]
  end
  subgraph driven [Driven adapters]
    walk[Filesystem walk]
    hasher[Staged BLAKE3 hasher]
    repo[SQLite repositories]
    trasher[Trash adapter]
    picker[Folder dialog]
  end
  window --> app
  app --> domain
  walk -.->|implements a port declared in app| app
  hasher -.->|implements a port declared in app| app
  repo -.->|implements a port declared in app| app
  trasher -.->|implements a port declared in app| app
  picker -.->|implements a port declared in app| app
```

Compile-time dependencies point inward. Adapters import `internal/app` so they can implement the port interfaces the use cases declared. `internal/app` does not import an adapter. `internal/domain` imports only the standard library.

| Path | Role |
| --- | --- |
| `cmd/hdsort` | Composition root. Builds adapters and opens the native review window. |
| `internal/domain` | Content ID, groups, keeper ranking, plan checks, layout strategy results. Pure functions. |
| `internal/app` | Use cases: scan, reconcile, decide, apply, propose layout. Declares the port interfaces it calls. |
| `internal/adapters/filesystem` | Walk, skip rules, native folder dialog, and the default application for one file. |
| `internal/adapters/hash` | Size, partial BLAKE3, full BLAKE3. |
| `internal/adapters/similar` | Average hash for JPEG, PNG, and GIF. Simhash for `.txt` and `.md`. |
| `internal/adapters/sqlite` | `LibraryRepository` and `SessionRepository`. WAL mode. |
| `internal/adapters/trash` | Freedesktop Trash layout; macOS and Windows behind build tags. |
| `internal/adapters/gui` | Native review window. Gio draws it. The use cases do not import Gio. |
| `internal/adapters/http` | Loopback routes, cookie, and review page. Tested. The command does not start it. |

Port interfaces stay small and live next to the use case that calls them (Go Code Review Comments: the consumer owns the interface).

## Review window

The review shows one tool at a time: Duplicates, Similar, Make space, Empty, Temporary, Does not open, and Arrange by type. After a scan, Duplicates is selected. Compare covers that tool’s list with the group’s copies, and Back uncovers the list without changing a mark. Duplicates lists every exact group. Similar lists every similar group and suggests no deletion. The other tools apply to one selected directory, which starts as the scan root. They show that directory’s name and its kept/total size, then the directories under the scan, then the folder actions. Duplicates and Similar do not show the directory list or the folder actions. Switching tools does not clear a mark, a confirmed move, or an originals choice. Each directory’s kept/total size is human-readable. The kept sum is the readable files the scan kept under that directory, including nested directories. The total sum is every regular file on disk there, including system metadata the scan does not list. A symlink is in neither sum. A set row has no size. The text is the same form as a file size, such as `15 B/23 B` or `1.5 MB/2.0 MB`. A directory tool lists the directories under the scan so the owner can select one. Duplicate and similar groups are not rows in that list. A file that is unique, a symlink, or a dataless placeholder is not listed. While a file is still being read it can appear; it leaves when the scan knows it is not a duplicate. An exact or similar group is one row, filed under the suggested keeper’s folder, or under the first member’s folder when the group has no recommendation. Every directory from the scan root down to that folder is a node, including a directory that has no set of its own. A directory that contains a kept file is a node even when it has no duplicate set. A directory that is not on a path to a kept file or a duplicate set is absent. A folder outside the scan root is one node named with its cleaned absolute path. Clicking a directory name selects that directory and does not clear a mark. A directory tool offers a button that marks the folder and everything inside it for Apply. The button is quiet until the mark is on, and accent while the mark is on. A second click clears the mark. The directory stays until Apply. Apply calls Trash once with that directory. It does not also trash a file path inside it, and it does not write a library entry for a file inside it. A directory outside the scan root is refused. Make space, Empty, Temporary, Does not open, and Arrange by type each show only that tool. Empty lists the empty files and empty directories. An empty directory has no child directory and the walk returned nothing inside it. A directory that only contains a skipped symlink is not empty. Empty rows use Delete or the folder mark, and Apply removes them. Under that list, temporary names are shown: a base name that ends with ~, .tmp, .temp, .swp, or .swo, or starts with ~$, compared without regard to case. dist does not match. Delete marks the file, and Apply removes it. A file inside a kept originals folder is omitted. A unique file is confirmed by the mark. A member of an exact or similar group still uses the last-copy warning. Each .jpg, .jpeg, .png, and .gif file that the standard-library image decoder rejects is shown. The extension match ignores case. A file that decodes is absent, and a file inside a kept originals folder is absent. Delete marks the file, and Apply removes it. A unique file is confirmed by the mark. A member of an exact or similar group still uses the last-copy warning. Make space lists readable files under the directory that are not empty, not inside a kept originals folder, and not members of an exact or similar group. The reference instant is a recorded last-opened time, otherwise the modification time, otherwise a non-zero birth time. A non-zero access time is not last opened. The list starts at 20 rows in Default order, older instant first and then larger size. Cleanup orders by the instant and the path. Space orders by size. A minimum size and a minimum age can drop dated files. A file with no reference instant is not dropped by the age filter, and it fills the list only when fewer dated files remain than the chosen count. Delete toggles a delete decision and does not remove the file. Apply moves the marked files and leaves an unmarked file. A second Delete clears the mark. Clicking a set selects the set. A set that would trash the last copies of a file is marked in the outline until that file is confirmed. The compare pane then shows an accent warning above the previews: each copy selected for deletion, as its path relative to the scan root, and a button that confirms only that file. Paths drawn in the window are relative to the chosen folder. Sizes are shown as B, KB, MB, or GB. The selected set opens beside the list, separated from it by a rule. Each copy is its own bordered column: a preview, the relative path, the size, an Open button, and one radio group for Keep, Delete, and Skip. Open asks the operating system to open that copy in its default application. It uses the cleaned absolute path, and it does not record a decision or trash the file. The selected radio is the recorded decision. When there is no decision, a recommendation selects Keep on the keeper and Delete on each path in the delete list. Showing that suggestion does not record it. Apply and Dry run record the shown Keep or Delete, and clicking a radio that is already selected records that same choice. A tie and every similar group leave the radios clear and gain no decision until the owner selects one. The preview is the operating-system thumbnail when that call returns one. Otherwise a JPEG, PNG, or GIF uses the existing thumbnail, and any other type shows an empty preview well. The owner can skip one copy or the whole set, and can keep every file of the open type in that folder while deleting copies that live in other folders. Decisions still store the absolute path. About opens its own window with the version, the build time when a release recorded one, and the copyright line. The review window stays as it is. On macOS the application menu records that request and returns. Check for Updates offers a download only when the latest GitHub release is newer, and that button opens the release page. When that release is not newer, About shows “Nothing new today.”

Start scan, the progress bar, Dry run, and Apply share one row. The bar names the action that is running, and only that action’s control is disabled. A path in that label is relative to the scan root. The path passed to Trash stays absolute. When Apply succeeds, the window starts that same scan again on the chosen folder. The owner is not asked to pick the folder again. The review drops the previous result while the scan runs, then shows the new result in the selected tool. Duplicates is selected again. A failed Apply leaves the error in the note and leaves the previous review in place. Dry run and trashing a selected folder do not start this scan.

```mermaid
sequenceDiagram
  actor Owner
  participant Window as Review window
  participant Scan as Scan use case
  participant Trash as Trash port
  participant Browser as Browser
  participant About as About window
  Owner->>Window: Choose a tool
  opt The owner opens About
    Owner->>Window: About
    Note over Window: The menu action returns. The review stays
    Window->>About: Open the popup
    About-->>Owner: Version, build time, and copyright
    Owner->>About: Check for Updates
    alt A newer release exists
      About-->>Owner: Download that version
      Owner->>About: Download
      About->>Browser: Open the release page
    else The latest release is not newer
      About-->>Owner: Nothing new today.
    else The check fails
      Note over About: The popup stays as it was
    end
  end
  alt The tool applies to a directory
    Owner->>Window: Select the directory
    Window-->>Owner: Name, kept/total size, the directories, and that tool only
    alt The owner marks a file or the folder and applies
      Owner->>Window: Delete, or Trash the folder
      Note over Window: A second click clears the mark. The file or folder stays until Apply
      Owner->>Window: Apply
      Window->>Trash: Move the marked files and the marked directory
      Note over Window: An unmarked file and an unmarked folder stay
      Window->>Scan: Scan the same folder
    end
  else The tool lists groups
    Owner->>Window: Compare
    Note over Window: Compare covers the list
    Window-->>Owner: Bordered columns, relative paths, sizes, and previews
    Owner->>Window: Back
    Note over Window: The list returns. Marks stay
    opt The set would trash the last copies
      Window-->>Owner: Accent warning in the preview pane
      Owner->>Window: Delete these copies
    end
    alt The owner inspects one copy
      Owner->>Window: Open
      Window-->>Owner: That file in its default application
    else The owner chooses one copy
      Owner->>Window: Select Keep, Delete, or Skip
      Note over Window: A click records that choice, including when it is already selected
    else The owner skips the set
      Owner->>Window: Skip set
    else The owner keeps this folder
      Owner->>Window: Apply to all files of this type in this folder
    end
  end
  opt Apply succeeded
    Window->>Scan: Scan the same folder
    Scan-->>Window: New groups
    Window-->>Owner: The selected tool shows the new result
  end
  Note over Window: Accent fills Apply, the folder action, the trash-folder button while it is marked, and the last-copy warning
```

A role is the system color when the operating system provides it, including its alpha. Otherwise it comes from the Aqua or Dark Aqua fallback. The accent fills only Apply, “Apply to all files of this type”, the trash-folder button while that folder is marked, and the last-copy warning in the preview. Every other control uses the control color, the text color, and a separator border. Borders use the separator, not the text color. Titles use the text color. Paths, sizes, hints, and row status use the secondary text color. Columns and the preview well use the surface color. The window repaints when the appearance changes.

## Vocabulary

| Term | Meaning |
| --- | --- |
| Content ID | BLAKE3 of the full file bytes. Empty files have a content ID. |
| File ref | Path, size, modification time, content ID, and whether the file was readable. |
| Exact group | Two or more file refs with the same content ID and a size greater than 0. A file of size 0 keeps its content ID and is not a member. |
| Similar group | Two or more file refs that a cited similarity strategy matched and whose content IDs differ. No delete recommendation. |
| Library entry | A survivor: content ID, current path, size, modification time, indexed time, and whether it is stale. A stale entry is not a survivor. |
| Recommendation | Optional. Keeper path, paths suggested for Trash, and one reason code. |
| Decision | The user’s confirmation for one path: keep, delete, or skip. |
| Layout move | A proposed rename or relocation inside the scan root. Inactive until confirmed. |
| Session | One scan: root, exact groups, similar groups, decisions, moves, status (`open`, `applied`). |

## Content identity

The hasher is a Pipes and Filters pipeline (ADR-0007).

```mermaid
flowchart TD
  files[Files in the scan root]
  small{Under 128 KiB?}
  size{Shares a size with another file?}
  partial[Filter: BLAKE3 of the first and last 64 KiB]
  collide{Shares that partial hash?}
  full[Filter: BLAKE3 of all bytes]
  id[Content ID]
  stop[Not fully read]
  files --> small
  small -->|yes| full
  small -->|no| size
  size -->|no| stop
  size -->|yes| partial
  partial --> collide
  collide -->|yes| full
  collide -->|no| stop
  full --> id
```

The partial filter covers the first 64 KiB and the last 64 KiB, and only when the file is at least 128 KiB. Smaller files go straight to the full hash. A large file that is alone in its size bucket, or whose partial hash matches no other file in that bucket, is not fully read and has no content ID. The content ID is only the full digest, computed by `lukechampine.com/blake3` (ADR-0007).

Walk rules, applied before hashing:

- Do not follow symlinks. Report each one on the session as skipped, with the link destination, so the owner can see that the path was not compared. The reason is `broken-symlink` when that destination does not exist, and `symlink` otherwise. Listing the link does not delete it.
- Skip directories named `.git` or `node_modules`.
- Skip the hdsort data directory (ADR-0008).
- Skip system metadata. The base name is compared without regard to case. A matching file is not hashed and is not listed as skipped. A matching directory is not entered. The file names are `.DS_Store`, `.localized`, `Icon` followed by a carriage return, a name that begins with `._`, `.com.apple.timemachine.donotpresent`, `Thumbs.db`, `ehthumbs.db`, `ehthumbs_vista.db`, `desktop.ini`, and `.directory`. The directory names are `__MACOSX`, `.Spotlight-V100`, `.fseventsd`, `.Trashes`, `.Trash`, `.Trash-` followed by digits only, `.TemporaryItems`, `.DocumentRevisions-V100`, `.apdisk`, `$RECYCLE.BIN`, and `System Volume Information`.
- Skip dataless or unhydrated cloud placeholders. Report them on the session as skipped. Do not download them in order to hash them.

## Keeper policy

The keeper policy is a Strategy. The default strategy ranks file refs that already share a content ID. Higher rank is the suggested keeper.

1. `library_survivor` — this path is the current valid library entry for that content ID. A stale entry does not rank.
2. `plain_name` — the file name does not match a generated-copy rule. The other names do.
3. `newer_mtime_tiebreak` — the ranks above were equal, and this file’s modification time is later. The reason text says the time was only a tie-break.

Generated-copy rules, matched against the base name:

- a space, an opening parenthesis, digits, and a closing parenthesis before the extension, such as `name (1).jpg`
- a `Copy of ` prefix
- the phrase `conflicted copy` anywhere in the base name

If those three signals still tie, the recommendation is absent. The user chooses. Absence is a missing value, not a recommendation whose reason code is empty. Version-looking words are not a signal.

After that rank, a kept originals folder is applied (ADR-0017). `DefaultKeeper` is not replaced. A path inside a kept folder is removed from the trash list. When one member is inside the folder and another is outside it, the keeper is a member inside the folder and the outside member is the delete suggestion. When every member is inside a kept folder, the group has no delete suggestion. "Keep for this scan" stores the cleaned absolute path on the session and a new scan drops it. "Remember as originals" stores it in the library until "Stop keeping this folder" removes it. The mark does not follow a renamed or moved directory.

A plan check in the domain rejects apply when:

- any trashed path has no delete decision, or
- the plan would remove every copy of a content ID that is not already in the library.

A library entry counts only when it has a content ID and a path and is not stale, and that path is not itself in the trash list. Trashing the library path as well as every in-scan copy is still last-copy loss.

When the library entry’s path is outside the scan root, the recommendation keeps that library path and suggests trashing the in-scan copies. The library file is not moved. When the library path is inside the scan and the bytes still match, that path is the keeper inside the one exact group.

## Reconcile

Before matching, the scan reconciles library entries whose stored path is inside the scan root.

```mermaid
flowchart TD
  entry[Library entry whose path is inside the root]
  exists{File still at that path?}
  same{Content ID unchanged?}
  refresh[Refresh size, modification time, and indexed time]
  stale[Mark the entry stale]
  entry --> exists
  exists -->|no| stale
  exists -->|yes| same
  same -->|yes| refresh
  same -->|no| stale
```

Refresh keeps the content ID and the path, and writes the file's current size, modification time, and a new indexed time. Marking stale keeps the stored content ID and path. A stale entry is not a duplicate of the files found in this scan. Matching uses the entries that are still valid.

## Similarity

Similarity is a second Strategy, invoked after exact grouping (ADR-0003, ADR-0010). A file that shares a content ID with another file in the scan is exact only and is not passed in. A file of size 0 is not passed in either.

```mermaid
flowchart TD
  files[Files that are not exact duplicates and whose size is greater than 0]
  kind{Extension}
  image[64-bit average hash]
  text[64-bit simhash]
  skip[No fingerprint]
  near{Hamming distance within the ADR-0010 cutoff?}
  group[Similar group, no delete recommendation]
  files --> kind
  kind -->|JPEG, PNG, or GIF| image
  kind -->|txt or md| text
  kind -->|anything else| skip
  image --> near
  text --> near
  near -->|yes, same kind| group
```

JPEG, PNG, and GIF use the 64-bit average hash from Buchner’s ImageHash library. Two images join a component when the Hamming distance is at most 10. `.txt` and `.md` use Charikar’s 64-bit simhash. Two texts join a component when the Hamming distance is at most 3. A similar group is one connected component. It has no delete recommendation. The owner can still record an explicit delete on a member.

## Exact-only mode

The default scan runs the similarity strategy above. An exact-only scan does not call it (ADR-0011). Near-duplicates stay ungrouped. Byte-identical files are still one exact group. The mode is stored on the session. Omitting it means similar files are included.

```mermaid
flowchart TD
  refs[Readable files]
  exact[Exact groups]
  mode{exactOnly?}
  sim[Similarity strategy]
  none[No similar groups]
  refs --> exact --> mode
  mode -->|no, the default| sim
  mode -->|yes| none
```

## Sessions and apply

```mermaid
stateDiagram-v2
  [*] --> open: scan finishes
  open --> open: user confirms a delete, keep, skip, or move
  open --> open: dry run records the shown choices and writes no files
  open --> applied: trash succeeded and survivors were upserted
  open --> open: trash failed and the library was left unchanged
```

Apply order is fixed (ADR-0004): record the Keep or Delete each radio is showing when no decision exists yet, validate the plan, trash the confirmed deletes, rename each confirmed move inside the scan root, then upsert survivors at their final paths. An unconfirmed move stays a proposal. A failed trash call leaves the library as it was and leaves the session open. The review window then keeps the previous outline and compare pane. A successful Apply is followed by a new scan of the same folder, and that scan replaces the review. A plan that would trash the last copy of a file the library does not keep waits for confirmation (ADR-0015, ADR-0016). The warning is in that file’s preview, not above the list. Apply trashes nothing until every such file is confirmed, and then it continues without a second click. It does not upsert those content IDs.

Dry-run (ADR-0009) records those same shown choices, runs that same validation, and returns the operations apply would perform: Trash paths, confirmed moves, and library upserts at the survivors’ final paths. It does not call Trash, does not rename files, and does not write the library. The session stays `open`. A rejected plan returns the same rejection apply would return.

The default layout strategy adds no moves (ADR-0005). Arrange by type (ADR-0018) proposes moves for the readable files under the selected directory into Images, Videos, Audio, Documents, or Archives, directly under the scan root. A file already in that directory, a file inside a kept originals folder, and a destination that is already proposed or already on disk are omitted. Confirming one move does not run it. Apply renames the confirmed moves and no others, and it does not trash those files. A confirmed move’s destination stays inside the scan root.

## HTTP surface

The product window is the native review window. This section documents the HTTP adapter that remains in the tree. The command does not listen.

All routes require the capability token, in the cookie `hdsort_token` or in `Authorization: Bearer`.

| Method and path | Behavior |
| --- | --- |
| `GET /?token=&scan=` | Sets the cookie and returns the review page for that session. Without `scan`, the page has empty sections and no Dry run or Apply controls. |
| `POST /scans` | Body is a folder path, or an empty body that triggers the folder-dialog port. Optional `exactOnly` (ADR-0011) limits the scan to byte-identical files. Omitted or false runs similarity. Starts a scan and returns a session id. |
| `GET /scans/{id}` | Session: groups, recommendations, decisions, skips, layout proposals. |
| `POST /scans/{id}/decisions` | Records keep, delete, or skip for one path (`path` and `choice`), or confirms one layout move (`moveFrom`). Sending both or neither is 400. |
| `POST /scans/{id}/dry-run` | UC-7. Returns the plan report and writes nothing. A form POST returns the review page with the report and the sentence “Nothing was changed.” `Accept: application/json` returns the same report as JSON with `changed: false`. Validation failure is the same rejection as apply. |
| `POST /scans/{id}/apply` | Runs apply. Returns the unapplied session with the error if Trash or validation fails. |
| `GET /scans/{id}/files/{fileID}/preview` | Bytes of a file that belongs to that session, looked up by the opaque file id. A `path` query or a body `path` is 400. An id from another session is 404. JPEG, PNG, and GIF at most 1 MiB are returned unchanged. Larger images of those types are a JPEG no wider than 320 pixels. Any other type at most 1 MiB is returned with `Content-Disposition: attachment`. A larger non-image is 415. |

A query or body that contains a filesystem path where a file id is required is a 400. An unknown file id is a 404. A missing token is a 401.

## Synced-folder hint

The review page shows a banner when a path segment of the scan root is one of: `CloudStorage`, `Mobile Documents`, `Dropbox`, `Google Drive`. The banner says that deleting the local file can delete the synced copy, and that the check is only a path-segment hint.

## Library file

The SQLite file lives in the OS application-data directory (ADR-0008). Tests pass a temporary path and never open the real library.

## What this document does not decide

- Code signing and notarization for macOS releases.
- A command that gathers library entries into a single folder.
