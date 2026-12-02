# Prompt 34 — Report an image that does not open

Read `docs/adr/0010-similarity-algorithms.md`, `docs/use-cases.md` (UC-2), and `prompts/33-temporary-files.md`.

Prompt 33 is already in effect. ADR-0010 decodes JPEG, PNG, and GIF with the Go standard library. A file with one of those extensions that does not decode has no image fingerprint. It is not reported on its own. No cited decoder exists here for audio or archives.

## Outcome

When a directory is selected, list each `.jpg`, `.jpeg`, `.png`, and `.gif` file under it that `image.Decode` rejects. The comparison of the extension ignores case. The row shows `DisplayPath` and "Trash". Trash behaves as in prompt 30. A file that decodes is absent. A file inside a kept originals folder is absent. Audio and archives are not part of this prompt.

## Acceptance tests

Use a temporary directory and the standard-library decoder. Do not open a window.

- `TestAcceptance_UndecodableImageIsReported`: a file named `broken.jpg` whose bytes are not a JPEG is listed. A one-pixel PNG named `ok.png` is not.
- `TestAcceptance_TrashBrokenImageRemovesIt`: trashing `broken.jpg` removes it from disk and from the next listing.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Update the UC-2 sentence. Do not add a decoder dependency.
