# Prompt 39 — About is a popup

Read `docs/architecture.md` (the review window), `docs/use-cases.md` (UC-2), `docs/adr/0019-about-release-check.md`, `prompts/37-about.md`, and `prompts/38-about-menu-stays-responsive.md`.

Prompt 38 is already in effect. About is drawn in place of the review. Check for Updates leaves the panel unchanged when the latest tag is equal or older, when the tag is not `vMAJOR.MINOR.PATCH`, when the request fails, or when the body has no release. UI strings are English.

## Outcome

About is its own window. The review window keeps showing the review. On macOS, “About hdsort” still opens it, and the menu action still calls `RequestAbout` and returns. The in-window control labeled “About” opens the same window. A second request while that window is open does not open another one. Closing About closes only that window and does not quit. Closing the review still quits, and About closes with it.

The About window shows the same icon, name, version, build time, and copyright as prompt 37. It still has “Check for Updates”, “Copy version info”, and, when a newer release exists, “Download {version}”. It has “Close”.

When the latest tag is a comparable `vMAJOR.MINOR.PATCH` and is equal or older, the About window shows the sentence `Nothing new today.` It does not offer a download and does not open a URL. A failed request, a non-200 response, a tag that is not that shape, or a body with no release still changes nothing and shows no error and no sentence. A later check that finds a newer release replaces the sentence with the download offer.

Update `CheckLatestRelease` so the caller can tell those three results apart. Do not add a module. Do not add a pattern. Leave ADR-0013 Accepted. Update ADR-0019 so an equal or older comparable tag shows `Nothing new today.`

## Acceptance tests

Do not open a window.

- `TestAcceptance_UpdateCheckSaysNothingNewToday`: the latest tag is `v1.2.3` and the running version is `v1.2.3`. The check reports `Nothing new today.` and no release page. The same is true when the latest tag is `v1.2.2`. No URL is opened.
- `TestAcceptance_UpdateCheckIsQuietWhenCurrent`: a non-200 response, and a tag that is not `vMAJOR.MINOR.PATCH`, still report no offer, no sentence, and open no URL.

`TestAcceptance_UpdateCheckOffersNewerRelease` stays as it is. `go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the review-window sentence and the About step in the sequences in `docs/architecture.md` and `docs/use-cases.md`. About is a separate window. The review stays in place. The nothing-newer result shows `Nothing new today.` DefaultLayout, deletion, and the license text stay as they are.
