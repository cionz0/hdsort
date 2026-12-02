# Prompt 35 — Report an image that does not open

Read `docs/adr/0010-similarity-algorithms.md`, `docs/use-cases.md` (UC-2), and `prompts/34-temporary-files.md`.

Prompt 34 is already in effect. ADR-0010 decodes JPEG, PNG, and GIF with the Go standard library. A file with one of those extensions that does not decode has no image fingerprint. It is not reported on its own. No cited decoder exists here for audio or archives. Deletion waits for Apply.

## Outcome

When a directory is selected, list each `.jpg`, `.jpeg`, `.png`, and `.gif` file under it that `image.Decode` rejects. The comparison of the extension ignores case. The row shows `DisplayPath` and "Delete". "Delete" toggles a delete decision, as in prompt 31. The file stays on disk until Apply. A file that decodes is absent. A file inside a kept originals folder is absent. Audio and archives are not part of this prompt. When the file is the only copy of its content, the mark confirms it. When it is a member of an exact or similar group, the existing last-copy warning still applies.

## Acceptance tests

Use a temporary directory and the standard-library decoder. Do not open a window.

- `TestAcceptance_UndecodableImageIsReported`: a file named `broken.jpg` whose bytes are not a JPEG is listed. A one-pixel PNG named `ok.png` is not.
- `TestAcceptance_BrokenImageMarkWaitsForApply`: marking `broken.jpg` leaves it on disk. Apply removes it. Clicking Delete again before Apply leaves it on disk.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the UC-2 sentence. Do not add a decoder dependency.
