# Prompt 38 — About menu stays responsive

Read `docs/architecture.md` (the review window), `docs/adr/0019-about-release-check.md`, `prompts/37-about.md`, and `internal/adapters/gui/window.go`.

Prompt 37 is already in effect. On macOS the application menu’s first item is “About hdsort”. Its action runs on the AppKit main thread. That thread is also the thread Gio uses for the window. `Window.Invalidate` from that thread runs the window wakeup directly (`runOnMain` calls the function when it is already on the main thread), so the menu action re-enters frame delivery and does not return to the run loop. The window stops. The in-window control labeled “About” runs during a frame and is not this path.

## Outcome

Clicking “About hdsort” opens the same panel and the window stays responsive. The owner can still close the panel, use the review, and open the menu again. The in-window “About” control still opens the panel. Check for Updates, Copy version info, and Download stay as prompt 37 left them.

The menu action calls `RequestAbout` and returns. `RequestAbout` lives in `internal/app`. When its redraw function is nil, it returns. When the function is not nil, `RequestAbout` starts that function on a new goroutine and returns without calling it. The redraw passed by the window sets the panel open and then calls `Window.Invalidate`. The menu action itself does not call `Window.Invalidate` or any other Gio window method. Do not add a module. Do not add a pattern.

## Acceptance tests

Do not open a window.

- `TestAcceptance_AboutMenuReturnsBeforeRedraw`: `RequestAbout(nil)` returns. `RequestAbout` with a redraw that blocks on a channel returns while that redraw is still blocked. After the channel is released, the redraw runs.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the review-window sentence and the About step in the sequences in `docs/architecture.md` and `docs/use-cases.md` so the menu action records the request and returns, and the panel opens on a later frame. Add the same fact to the consequences of ADR-0019. Leave ADR-0013 Accepted. DefaultLayout, deletion, and the license text stay as they are.
