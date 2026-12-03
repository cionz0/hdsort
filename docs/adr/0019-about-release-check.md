# ADR 0019: About may read the latest GitHub release

- Status: Accepted
- Date: 2026-12-03

## Context

ADR-0013 keeps the review in a native window. The command does not listen and a scan does not launch a browser. The same ADR keeps the product off a cloud API. The owner still needs to see which build is running, and to open the release page when a newer tag exists.

## Decision

About is its own window. The review window stays as it is. The About window shows the application icon, the name, `Version()` with this binary’s architecture, the build time when the linker set `main.built`, and the line `Copyright 2026 cionzo (https://github.com/cionz0/hdsort)`. On macOS the first item of the application menu is “About hdsort”. On Windows and Linux a control labeled “About” opens the same window. The menu item is inserted into the menu the window already creates. No new module is imported.

“Copy version info” copies those lines to the clipboard.

“Check for Updates” sends one GET to `https://api.github.com/repos/cionz0/hdsort/releases/latest`. That endpoint is the latest non-prerelease. The tag is compared with `Version()` as `vMAJOR.MINOR.PATCH`, numerically. A newer tag offers “Download {version}”. That button opens the release’s `html_url` in the browser and does not download a file. An equal or older comparable tag shows `Nothing new today.` A tag that is not that shape, a failed request, or a body with no release leaves the window unchanged and shows no error.

These are the only two exceptions to ADR-0013. A scan still does not open a browser. The program still does not listen and still does not call a cloud-storage API. ADR-0013 stays Accepted.

## Consequences

- A local build stays `v0.0.0` and has no build time until the release workflow sets `main.built` to the commit time.
- The check uses `net/http`. The browser open is the existing launcher port.
- The macOS menu item uses AppKit through cgo, which ADR-0012 already enables. It is not a new library.
- The macOS menu action records the request and returns. About opens in its own window. The redraw does not run on the menu thread. Closing About does not quit.
