# Prompt 23 — A shown choice is a decision

Read `docs/architecture.md` (Review window, Sessions and apply), `docs/use-cases.md` (UC-2, UC-4), `prompts/18-choice-radios.md`, and `prompts/22-last-copy-in-the-preview.md`.

Prompt 18 is already in effect: Keep, Delete, and Skip are radios. The selected radio is the recorded decision when one exists, and otherwise the suggestion. Prompt 22 is already in effect: the last-copy warning sits in the preview, and Apply continues only after every such file is confirmed.

## Outcome

Apply and Dry run see the choice the radio is showing. A suggested Delete is a delete decision for that path. A suggested Keep is a keep decision. A radio the owner already selected stays that choice.

Showing the suggestion still does not write a decision by itself. The write happens when the owner runs Apply or Dry run, and when the owner clicks a radio that is already selected. A group with no recommendation still has no radio selected and gains no decision until the owner selects one. A similar group still has no delete suggestion.

The last-copy warning is unchanged. It still appears when every copy of a file would be trashed, it still names the paths, and Apply still waits until that file is confirmed. A trash path whose radio shows neither Delete nor a recorded delete is still rejected.

## Acceptance tests

Use a temporary directory and the Freedesktop trash adapter. Do not open a window.

- `TestAcceptance_ShownDeleteIsADecisionOnApply`: an exact group recommends one keeper and two deletes. The owner has not clicked a radio. Apply trashes the two suggested deletes, leaves the keeper, and marks the session applied.
- `TestAcceptance_ShownKeepStaysOutOfTrash`: the same group. Apply does not trash the suggested keeper.
- `TestAcceptance_ClearRadiosStayUndecided`: a tied exact group has no radio selected. Apply adds no decisions and trashes nothing.
- `TestAcceptance_RecordedChoiceBeatsTheShownSuggestion`: a recorded keep on a suggested delete stays keep. Apply does not trash that path.

`go test ./...` and `go vet ./...` pass with cgo enabled.

## Notes

Do not change DefaultKeeper, the similar-group delete rule, Open, the last-copy warning text, or the release archive names. Update the Review window prose and the UC-2 sequence diagram in the same change.
