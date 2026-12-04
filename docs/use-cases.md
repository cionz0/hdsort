# Use cases

The person in these use cases is the owner of the files. The system is the hdsort process and the native review window it opens. Acceptance tests for each use case are listed in the prompt that implements it (`docs/development-plan.md`).

```mermaid
flowchart LR
  owner[File owner]
  uc1[UC-1 Scan a folder]
  uc6[UC-6 Reconcile the library]
  uc2[UC-2 Review exact duplicates]
  uc3[UC-3 Review similar files]
  uc5[UC-5 Review layout proposals]
  uc7[UC-7 Dry-run the plan]
  uc4[UC-4 Apply the confirmed plan]
  owner --> uc1
  uc1 --> uc6
  uc1 --> uc2
  uc1 --> uc3
  uc1 --> uc5
  uc2 --> uc7
  uc3 --> uc7
  uc5 --> uc7
  uc2 --> uc4
  uc3 --> uc4
  uc5 --> uc4
```

## UC-1 Scan a folder

The owner points hdsort at a folder. hdsort inventories the readable files, assigns content IDs, groups the files that share an ID, and opens a session. A content ID that appears once is not a group. A file of size 0 keeps its content ID and is not a member of an exact group or a similar group.

The walk does not follow symlinks, does not hash dataless placeholders, and skips `.git`, `node_modules`, and the hdsort data directory. It also skips system metadata, comparing the base name without regard to case and neither hashing it nor listing it as skipped: `.DS_Store`, `.localized`, `Icon` followed by a carriage return, a name that begins with `._`, `.com.apple.timemachine.donotpresent`, `Thumbs.db`, `ehthumbs.db`, `ehthumbs_vista.db`, `desktop.ini`, `.directory`, and the directories `__MACOSX`, `.Spotlight-V100`, `.fseventsd`, `.Trashes`, `.Trash`, `.Trash-` followed by digits only, `.TemporaryItems`, `.DocumentRevisions-V100`, `.apdisk`, `$RECYCLE.BIN`, and `System Volume Information`. Each symlink is listed on the session with its destination. The reason is broken-symlink when that destination does not exist, and symlink otherwise. Listing the link does not delete it. Dataless placeholders are listed too, so the owner can see that those paths were not compared.

```mermaid
sequenceDiagram
  actor Owner
  participant Window as Review window
  participant Scan as Scan use case
  participant Disk as Filesystem
  participant Hash as Hasher
  Owner->>Window: Choose folder and exact-only or also similar
  Window->>Scan: Start scan
  Scan->>Disk: Walk the root
  Disk-->>Scan: Readable files except system metadata, plus symlinks and skipped placeholders
  Scan->>Hash: Content ID for each readable file
  Hash-->>Scan: Content IDs
  Note over Scan: Two or more files with one content ID form an exact group, except a file of size 0
  alt exactOnly
    Note over Scan: The similarity strategy is not called
  else Default
    Note over Scan: Similarity runs after the exact groups
  end
  Scan-->>Window: Open session with exact groups and skipped paths
  Note over Window: Expandable folder outline. The scan root starts expanded. A unique file is not listed.
```

Two readable files with the same bytes produce the same content ID. Two empty files share that ID and stay out of every group. Two files that share a size and share the first and last 64 KiB but differ in the middle produce different content IDs. With exact-only off, near-duplicates continue into UC-3. With exact-only on, those near-duplicates stay ungrouped.

## UC-2 Review exact duplicates

The owner looks at exact groups. Each group is either given one recommendation or left without one when the keeper policy ties.

```mermaid
sequenceDiagram
  actor Owner
  participant Window as Review window
  participant Policy as Keeper policy
  participant Scan as Scan use case
  participant Trash as Trash port
  participant Browser as Browser
  participant About as About window
  Window->>Policy: Exact group
  alt A library survivor or a plain name wins
    Policy-->>Window: Keeper, delete list, reason code
  else Names and library rank still tie
    Policy-->>Window: No recommendation
  end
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
    opt The owner marks a listed file
      Owner->>Window: Delete
      Note over Window: The file stays on disk. A second Delete clears the mark
    end
    opt The owner marks the folder
      Owner->>Window: Trash the folder
      Note over Window: The directory stays on disk. A second click clears the mark
    end
    opt The owner applies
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
    alt The owner inspects one copy
      Owner->>Window: Open
      Window-->>Owner: That file in its default application
    else The owner knows which copy to keep
      Owner->>Window: Select Keep, Delete, or Skip
      Note over Window: A click records that choice, including when it is already selected
    else The owner does not know
      Owner->>Window: Skip the set
    else The owner keeps a whole folder
      Owner->>Window: Apply to all files of this type in this folder
    end
  end
```

The recommendation the owner sees follows the rank in `docs/architecture.md`:

- A library survivor outside the folder is the keeper. The in-folder copies are the delete suggestion. The library file is not given a new path.
- Among copies that are all inside the folder, a name that is not a generated copy outranks `name (1)`, `Copy of name`, and a Dropbox `conflicted copy` name.
- When those signals tie, the newer modification time wins, and the reason code is `newer_mtime_tiebreak`. The reason text says that the time was only a tie-break.
- When the modification times also tie, there is no recommendation.

`report_v1.pdf` and `report_final.pdf` with different bytes do not form a group. With identical bytes they do, and the version words still do not pick the keeper.

The owner’s decision is stored against the file id. Open does not record a decision: it hands the copy’s cleaned absolute path to the default application. Keep, Delete, and Skip are radios. The selected radio is the recorded decision, or the suggestion when none is recorded. Showing the suggestion does not record it. Apply and Dry run record that shown Keep or Delete, and clicking a radio that is already selected records that same choice. A tie leaves them clear and records nothing until the owner selects one. The path on a decision is the absolute path; the window draws that path relative to the scan root and draws the size in B, KB, MB, or GB. A directory tool lists the directories under the scan. The directory’s name selects it. Beside the name, the directory shows its kept size and its total size in the same human-readable form as a file, such as `15 B/23 B`. Duplicates and Similar do not show that list. Compare covers the group list, and Back uncovers it without changing a mark. The kept size is the readable files the scan kept under that directory. The total size is every regular file on disk there, including system metadata that is not listed. A symlink is in neither size. Selecting a directory offers to mark that folder for Apply, and it offers "Keep for this scan", "Remember as originals", and "Stop keeping this folder". The button "Trash {name} and its contents" records a delete decision for the directory. A second click clears it. The directory stays on disk until Apply. Apply calls Trash once with that directory and does not also trash a file path inside it. It does not ask the last-copy question again for a path inside the marked directory. It does not write a library entry for a file inside it. Dry run reports the directory and does not trash it. A directory outside the scan root is refused, and nothing is recorded. A kept originals folder, a directory inside one, and a directory that contains one are refused, and the tree stays in place. Under that list, every file of size 0 and every empty directory under the selected directory is shown. An empty directory has no child directory, and the walk returned nothing inside it. A directory that only contains a skipped symlink is not empty. Its parent is not empty. An empty file uses Delete. An empty directory uses the folder mark. Both stay on disk until Apply. Under that list, each readable file whose base name ends with ~, .tmp, .temp, .swp, or .swo, or starts with ~$, is shown without regard to case. dist does not match. The row shows the relative path and Delete. Delete toggles a delete decision, and the file stays on disk until Apply. A file inside a kept originals folder is omitted. When the file is the only copy, the mark confirms it. When it is a member of an exact or similar group, the existing last-copy warning still applies. Each .jpg, .jpeg, .png, and .gif file under the directory that the standard-library image decoder rejects is shown. The extension match ignores case. A file that decodes is absent. The row shows the relative path and Delete. Delete toggles a delete decision, and the file stays on disk until Apply. A file inside a kept originals folder is absent. When the file is the only copy, the mark confirms it. When it is a member of an exact or similar group, the existing last-copy warning still applies. A readable file under the directory, including a nested file, is eligible when its size is not 0, it is not inside a kept originals folder, and it is not a member of an exact or similar group. The reference instant is a recorded last-opened time, otherwise the modification time, otherwise a non-zero birth time. A non-zero access time is not last opened. The zero time means the time is absent. The owner chooses how many rows to show, starting at 20, a minimum size in bytes, and a minimum age in days. Zero does not remove files. Default lists the older instant first and, for the same instant, the larger file first. Cleanup uses the instant and then the path. Space uses the size. The age filter drops a dated file that is too recent and does not drop a file with no reference instant. Undated files fill the list only when fewer than the chosen count of dated files remain, largest first. A row shows the relative path, the size, Opened, Modified, Created, or Unknown, and Delete. Delete starts clear. Clicking it records a delete decision. Clicking it again removes that decision. The file stays on disk until Apply. Apply trashes the marked files with the duplicate plan, does not write a library entry for a trashed Make space file, and does not ask the last-copy question again for that unique file. Dry run reports the marked paths and does not trash them. A duplicate set keeps the existing last-copy warning. Selecting a set does not trash anything. Skip on a set records skip for every member. Applying the folder action records keep for every matching exact member in that folder and delete for members of those groups in other folders. It does not decide a similar group, and it does not decide an exact group of a different type.

When the scan root has a synced-folder path segment (`CloudStorage`, `Mobile Documents`, `Dropbox`, or `Google Drive`), the window shows the banner from `docs/architecture.md` before the owner confirms a delete.

## UC-3 Review similar files

The owner inspects files that are close but not byte-identical. The window shows them apart from exact groups and does not suggest which one to delete.

```mermaid
sequenceDiagram
  actor Owner
  participant Scan as Scan use case
  participant Sim as Similarity strategy
  participant Window as Review window
  Scan->>Sim: Files that are not exact duplicates
  alt JPEG, PNG, or GIF
    Sim->>Sim: 64-bit average hash, Hamming distance at most 10
  else txt or md
    Sim->>Sim: 64-bit simhash, Hamming distance at most 3
  end
  Sim-->>Window: Similar group, no delete recommendation
  Owner->>Window: Explicit keep, delete, or skip
  Note over Window: A byte-identical pair never arrives here
```

ADR-0010 fixes the fingerprints. The separation this use case already required stays: no recommended deletes, and no overlap with exact groups. The owner can still record an explicit delete on a similar-group member. A similar group leaves Keep, Delete, and Skip clear until the owner selects one. An exact-only scan (ADR-0011) does not enter this use case.

## UC-4 Apply the confirmed plan

The owner asks hdsort to carry out the decisions. hdsort checks the plan, moves confirmed deletes to Trash, renames confirmed moves inside the scan root, and only then records survivors at their final paths. While a file is moving to Trash, the progress bar names that path relative to the scan root and Apply is disabled. Dry run and Start scan stay enabled. When every step succeeds, the review window starts a new scan of the same folder, the same scan as Start scan, and the selected tool shows that result. Duplicates is selected again. A failed Apply does not start that scan, and the previous review stays. A plan that would trash a path inside a kept originals folder is rejected, and Trash is not called.

```mermaid
sequenceDiagram
  actor Owner
  participant Apply as Apply use case
  participant Trash as Trash port
  participant Disk as Filesystem
  participant Library as Library repository
  participant Window as Review window
  participant Scan as Scan use case
  Owner->>Apply: Apply session
  Apply->>Apply: Record the shown Keep and Delete
  Apply->>Apply: Reject unconfirmed deletes
  alt A trash path is inside a kept originals folder
    Apply-->>Owner: Nothing is trashed
  end
  alt The plan would trash the last copy of a file
    Apply-->>Owner: Accent warning in that file's preview
    Owner->>Apply: Confirm that file's copies
    Apply-->>Owner: Apply continues when every such file is confirmed
  else A copy or a library entry remains
    Apply->>Apply: Accept the plan
  end
  Apply->>Trash: Move each confirmed delete
  Note over Apply,Trash: The progress bar names that path relative to the scan root and Apply is disabled
  alt Every trash call succeeded
    Trash-->>Apply: Ok
    Apply->>Disk: Rename each confirmed move inside the root
    Apply->>Library: Upsert survivors at their final paths
    Apply-->>Window: Session applied
    Window->>Scan: Scan the same folder
    Scan-->>Window: New groups
    Window-->>Owner: Updated outline and compare pane
  else A trash call failed
    Trash-->>Apply: Error
    Apply-->>Owner: Session still open, library unchanged
    Note over Window: The previous review stays
  end
```

The last-copy rule: if the content ID is not already a valid library entry, the plan must leave at least one copy outside Trash, unless the owner confirms that file. The warning is in the compare pane of that set. It uses the accent, lists each selected copy as its path relative to the scan root, and does not show the content ID. Confirming one file does not confirm another. Apply trashes nothing until every such file is confirmed, and then it continues. It does not record those content IDs in the library. Changing a choice clears that file’s confirmation. A library entry is valid when it has a content ID and a path and is not stale, and it keeps the content only when that path stays out of Trash. The owner can delete in-folder copies of a file the library already keeps without this extra confirmation.

A synced-folder banner does not block apply. It is shown in UC-2 so the confirmation happens with that warning already visible.

## UC-5 Review layout proposals

The owner sees a list of moves for the files that remain. The default strategy’s list is empty, so a folder that only needed deduplication shows no moves. Arrange by type, on the selected directory, proposes a move for each readable file under it whose extension matches Images, Videos, Audio, Documents, or Archives. The destination directory is directly under the scan root, and the file name stays the source base name. Any other extension is not proposed. A file already in that directory, a file inside a kept originals folder, and a file whose destination is already proposed or already on disk are not proposed. The proposal does not move the file. Confirming one move does not move it. Apply renames the confirmed moves and leaves the others in place. Arrange by type does not trash files.

```mermaid
sequenceDiagram
  actor Owner
  participant Layout as Layout strategy
  participant Window as Review window
  participant Disk as Filesystem
  Layout-->>Window: Zero moves from the default strategy
  Owner->>Window: Arrange by type
  Window->>Layout: Readable files under the selected directory
  Layout-->>Window: Unconfirmed moves inside the scan root
  alt The owner confirms one move
    Owner->>Window: Confirm
    Note over Window: The file stays until Apply
    Owner->>Window: Apply
    Window->>Disk: Rename the confirmed move
    Note over Window: An unconfirmed move stays
  else The list is empty or the owner skips
    Window-->>Owner: Paths stay where they are
  end
```

A proposal whose destination leaves the scan root is rejected and is not shown as a confirmable move. Confirming a move does not run it until UC-4 apply. After a successful apply, the library path is the destination path.

## UC-6 Reconcile the library

UC-1 runs this before it compares the folder with the library. Entries that point outside the folder are left alone. Entries that point inside the folder are checked against the disk.

```mermaid
sequenceDiagram
  participant Scan as Scan use case
  participant Library as Library repository
  participant Disk as Filesystem
  Scan->>Library: Entries under the scan root
  loop Each entry
    Scan->>Disk: Still at the stored path, same content ID?
    alt Missing or content changed
      Disk-->>Scan: No
      Scan->>Library: Mark stale
    else Unchanged
      Disk-->>Scan: Yes
      Scan->>Library: Refresh size, modification time, and indexed time
    end
  end
```

A stale entry does not make the remaining files look like duplicates of a missing original. Two remaining copies still become an exact group by their own content IDs. One remaining copy is a survivor candidate, not a duplicate group.

## UC-7 Dry-run the plan

The owner asks the review window what the current decisions would do. hdsort runs the same checks as UC-4 and shows the Trash paths, the confirmed moves, and the library rows it would write. Files, Trash, and the library stay as they were. The session stays `open`. Apply remains a separate action.

```mermaid
sequenceDiagram
  actor Owner
  participant Window as Review window
  participant Plan as Plan preview
  participant Disk as Filesystem and library
  Owner->>Window: Dry run
  Window->>Plan: Record the shown Keep and Delete
  Window->>Plan: Same checks as apply
  alt The plan is valid
    Plan-->>Window: Trash list, moves, library upserts
    Window-->>Owner: Report, and Nothing was changed
    Note over Disk: No writes
  else The plan is rejected
    Plan-->>Window: Same rejection apply would return
    Window-->>Owner: Rejection, and Nothing was changed
    Note over Disk: No writes
  end
```

A dry-run records a shown Keep or Delete that is not yet a decision. It does not trash files, does not write the library, and does not replace Apply.

## Out of scope for these use cases

- Calling a cloud provider API, or hydrating a dataless file so it can be hashed.
- Deleting without a decision recorded on that file id.
- Proposing a folder layout that moves files out of the scan root.
- Choosing a keeper from a similar group on the owner’s behalf.
