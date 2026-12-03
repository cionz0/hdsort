# hdsort

hdsort scans a folder on your machine, finds duplicate files, and asks you before it deletes anything. Files you keep are recorded in a local library. The next scan compares the new folder both with itself and with that library.

The review UI is a native window. From that window the owner can dry-run the current decisions and see what would change; a dry-run writes nothing. The files never leave the computer. Cloud copies are included only when a sync client has already stored them in a local folder.

This repository is the specification and the build plan. The module, package tree, version command, domain model, content-identity scan, keeper policy, SQLite library, apply, similar groups, exact-only scan mode, scan start, previews, the native review window, and the release workflow exist. The loopback review adapter remains tested and is not what `./hdsort` opens. Each file in [`prompts/`](prompts/) is one implementation session, in the order listed in [`docs/development-plan.md`](docs/development-plan.md).

## Documentation

| Document | What it settles |
| --- | --- |
| [docs/architecture.md](docs/architecture.md) | Context, containers, components, and the rules the code has to follow. Prose plus diagrams. |
| [docs/use-cases.md](docs/use-cases.md) | What the file owner can do, each with a sequence diagram. |
| [docs/patterns.md](docs/patterns.md) | The only design patterns, architectural styles, and practices the project may use, each with a citation. |
| [docs/adr/](docs/adr/) | Architecture decision records. |
| [docs/development-plan.md](docs/development-plan.md) | The prompt order and which prompts are done. |
| [prompts/](prompts/) | The session prompts. Acceptance tests inside each prompt are the definition of done. |

Project rules for contributors and agents live in [`.cursor/rules/`](.cursor/rules/): English artifacts, tests as acceptance, cited patterns only, and diagrams kept next to the prose.

## Build and run

Toolchain: Go 1.27 (stable 1.27.4 at the time of writing): <https://go.dev/dl/>.

```bash
go test ./...
go vet ./...
go build -o hdsort ./cmd/hdsort
./hdsort
```

`./hdsort` opens the native review window. A scan skips system metadata such as `.DS_Store`, `Thumbs.db`, and `__MACOSX`, and it does not list those paths. It does not listen. About can read the latest GitHub release and open that page when the owner clicks Download. The left pane is an expandable folder outline. On a new scan only the chosen folder starts open. Each folder shows its own name and a human-readable kept/total size, such as `15 B/23 B`. Selecting a folder marks that folder for Apply, or keeps it as originals for this scan or in the library. A kept folder is not emptied. The folder stays on disk until Apply. The same pane lists Make space under that folder, and under it the empty files, the empty folders, the temporary names such as notes~ and draft.tmp, and the JPEG, PNG, and GIF files that do not open. Delete marks a file or an empty folder, and Apply removes what is marked. Nothing is removed until Apply. Arrange by type proposes moves into Images, Videos, Audio, Documents, or Archives. Confirm one move, and Apply runs the confirmed moves. Selecting a duplicate set opens bordered columns. Paths are relative to the chosen folder, and sizes are shown as B, KB, MB, or GB. Open launches that copy in the default application and does not delete it. Keep, Delete, and Skip are radios; the suggestion is selected until the owner chooses. Apply and Dry run record that shown Keep or Delete, and clicking a radio that is already selected records it. The progress bar shows paths relative to the chosen folder. A preview uses the operating-system thumbnail when that call returns one. Colors follow the system semantic colors, including their alpha, and otherwise the Aqua or Dark Aqua fallback. The accent fills Apply, the exact-folder action, the trash-folder button, and the last-copy warning in the preview. That warning names the copies of the selected file, and Apply continues only after every such file is confirmed. A successful Apply scans the same folder again and the outline and the compare pane show the new result. A build from source keeps the version `v0.0.0`. A release build replaces it with `-ldflags "-X main.version=vX.Y.Z"`.

## Install a release

Release tags follow [Semantic Versioning 2.0.0](https://semver.org/): `vMAJOR.MINOR.PATCH`, with an optional pre-release suffix `-alpha.N`, `-beta.N`, or `-rc.N`. Each push that publishes the project is tagged with the next number: a breaking change raises MAJOR, new behavior raises MINOR, and a fix or a documentation-only change raises PATCH. Pushing that tag is the version step. GitHub Actions builds each archive with cgo on a runner of that operating system, writes the tag into the binary, and attaches the archives to the [GitHub Release](https://github.com/cionz0/hdsort/releases). That job then deletes every release older than the two newest. The git tags stay, so an older version can still be built from that tag. A local checkout stays `v0.0.0` until that tag is written into the binary.

Download the archive for this computer from the [GitHub Release](https://github.com/cionz0/hdsort/releases). Go is not required. Only the two newest releases stay on that page.

| Machine | Archive |
| --- | --- |
| macOS Intel | `hdsort_darwin_amd64.tar.gz` (contains `hdsort.app`) |
| macOS Apple silicon | `hdsort_darwin_arm64.tar.gz` (contains `hdsort.app`) |
| Linux x86-64 | `hdsort_linux_amd64.tar.gz` |
| Linux arm64 | `hdsort_linux_arm64.tar.gz` |
| Windows x86-64 | `hdsort_windows_amd64.zip` (contains `hdsort_windows_amd64.exe`) |

On macOS, expand the archive and open `hdsort.app`. Finder shows its icon. The release build marks the program executable. A download from the browser also sets the quarantine attribute, and macOS then refuses to open the app. Clear that attribute on the copy you keep:

```bash
tar -xzf hdsort_darwin_arm64.tar.gz
xattr -dr com.apple.quarantine hdsort.app
open hdsort.app
```

Use `hdsort_darwin_amd64.tar.gz` on Intel. If the executable bit inside the app is missing, restore it with `chmod +x hdsort.app/Contents/MacOS/hdsort`.

On Linux, expand the archive. The program is the file `hdsort_linux_amd64` or `hdsort_linux_arm64`. The archive also contains `hdsort.png` and `hdsort.desktop`; the file manager shows that icon after the desktop entry is installed. If the program is not executable, mark it and start it:

```bash
tar -xzf hdsort_linux_amd64.tar.gz
chmod +x hdsort_linux_amd64
./hdsort_linux_amd64
```

On Windows, expand the zip and run `hdsort_windows_amd64.exe`. It carries the same icon. When Explorer blocks a file downloaded from the browser, unblock that exe and run it again.

A scan talks only to folders on that computer. About can read the latest GitHub release. It is not a cloud service.

## Status

Prompts 01 through 38 are done. No prompt is next. The notes under [Later ideas](#later-ideas) are not prompts and are not the next session.

## Later ideas

These are product notes only. They are not in [`docs/development-plan.md`](docs/development-plan.md), and no prompt exists for them yet. A session implements one only after a prompt is written. Where a note changes a rule that already has an ADR, that session adds a new ADR first.

Prompts 26 through 35 cover the other cleanup notes. Two notes stay here.

### Group similar videos and the same music

Give videos and music the same treatment similar groups already give JPEG, PNG, and GIF, and text. A video group compares frames. A music group compares tags or the audio itself. czkawka does both. Gemini 2 treats similar audio the same way it treats similar photos: nothing in the group is selected for deletion until the owner says so. The algorithm needs a citation and an ADR before a prompt.

### Report audio and archives that do not open

A JPEG, PNG, or GIF that the standard library cannot decode is listed in the selected folder, and Apply removes a marked one. Audio and archives stay here until a prompt can cite a decoder. The owner would still decide whether to trash one.

## License

Noncommercial use is free under the [PolyForm Noncommercial License 1.0.0](https://polyformproject.org/licenses/noncommercial/1.0.0). Every copy must keep this line:

```text
Required Notice: Copyright 2026 cionzo (https://github.com/cionz0/hdsort)
```

That notice is the credit.

Commercial use is not granted by that license. It needs a separate paid license from the copyright holder. Write to cionzoh@gmail.com. This repository does not set the price. A company using hdsort for its own files is commercial use. Personal, hobby, and noncommercial-organization use is free.
