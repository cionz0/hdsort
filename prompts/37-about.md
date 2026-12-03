# Prompt 37 — About hdsort

Read `docs/architecture.md` (the review window), `docs/adr/0013-native-review-window.md`, `prompts/12-native-window.md`, `prompts/11-release-binaries.md`, and `cmd/hdsort/version.go`.

Prompt 36 is already in effect. `Version()` is the Semantic Version string. A release build replaces it with `-ldflags "-X main.version=vX.Y.Z"`. An unset value stays `v0.0.0`. The macOS archive is `hdsort.app` with the existing icon. ADR-0013 says the command does not launch a browser and does not call a cloud API. The repository is public at `https://github.com/cionz0/hdsort`.

## Outcome

The owner can open an About panel. On macOS the application menu’s first item is “About hdsort” and it opens the panel. On Windows and Linux a control labeled “About” in the review window opens the same panel. The panel shows the existing application icon, the name hdsort, the version, the build time when one was linked, and the copyright line. It has “Copy version info” and “Check for Updates”.

Before any of that code, add ADR-0019. Leave ADR-0013 Accepted. ADR-0019 records the only two exceptions: a GET of the latest GitHub release for `cionz0/hdsort`, and opening that release’s page in the browser after the owner clicks the download button. Scanning still does not open a browser. The program still does not listen and still does not call a cloud-storage API. Do not add a module. Use `net/http` against `https://api.github.com/repos/cionz0/hdsort/releases/latest`, which is the latest non-prerelease. The release page is that response’s `html_url`.

“Check for Updates” compares that release’s `tag_name` with `Version()`. A comparable tag is `vMAJOR.MINOR.PATCH` with numeric parts. Compare the three numbers, not the text, so `v1.2.10` is newer than `v1.2.9`. When the latest tag is newer, the panel offers to download it and shows a button labeled “Download {version}”. That button opens `html_url` in the browser and does not download a file itself. When the latest tag is equal or older, when the tag is not comparable, when the request fails, or when the body has no release, the panel changes nothing. No error text.

The version line is `Version()` plus the architecture of this binary in parentheses, such as `v1.2.3 (arm64)`. It does not say Universal. The archives are one architecture each.

The build time is a second linker value, `main.built`, an RFC3339 timestamp. Empty means unknown. When it is set, the panel shows that instant in the local zone as `Jan 2, 2006, 3:04 PM`, then a relative phrase from the caller’s clock: `today` on the same calendar day, `1 day ago` after one day, and `n days ago` after more than one day. A future instant is `today`. When the build time is empty, that line is absent. The release workflow sets `main.built` to the commit time. A local build that does not set it stays undated.

The copyright line is exactly `Copyright 2026 cionzo (https://github.com/cionz0/hdsort)`. Do not add “All rights reserved”. Do not change the copyright holder or the license contact.

“Copy version info” places those same lines in the clipboard, one per line, omitting the date line when the build time is unknown. It does not open a network connection.

The text and the update check are functions in `internal/app`. The window only draws them. The check’s test uses `httptest`. The browser is a port, the same kind of boundary fake as the folder dialog: the test records the URL and does not open a browser. Gio is already cited. If the macOS application menu needs a library that is not already required, stop and add that to ADR-0019 before importing it.

## Acceptance tests

Do not open a window. Pass the clock and the build time in. Do not read the executable’s modification time.

- `TestAcceptance_AboutShowsVersionAndCopyright`: version `v1.2.3`, architecture `arm64`, build time 1 December 2026 22:11 UTC, and a clock one day later. The lines are `hdsort`, `v1.2.3 (arm64)`, the formatted local time with `1 day ago`, and `Copyright 2026 cionzo (https://github.com/cionz0/hdsort)`. The text does not contain `Universal` or `All rights reserved`.
- `TestAcceptance_AboutOmitsUnknownBuildTime`: an empty build time leaves the date line out. The version line is `v0.0.0 (amd64)`.
- `TestAcceptance_AboutCopyText`: the copy text is those lines joined by newlines, and the undated case has no blank date line.
- `TestAcceptance_UpdateCheckIsQuietWhenCurrent`: the latest release tag is `v1.2.3` and the running version is `v1.2.3`. The check offers nothing and does not open a URL. The same is true for a latest tag `v1.2.2`, for a non-200 response, and for a tag that is not `vMAJOR.MINOR.PATCH`.
- `TestAcceptance_UpdateCheckOffersNewerRelease`: the latest release is tag `v1.2.10` with an `html_url`. The running version is `v1.2.9`. The offer names `v1.2.10` and that URL. The download action passes that URL to the browser port and no other URL.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the review-window sentence and the sequence so About opens this panel, the check reads the latest GitHub release, and the download button opens that page. Update the sentence that says the process never opens a browser, and point it at ADR-0019. The release workflow writes `main.built`. DefaultLayout, deletion, and the license text stay as they are.
