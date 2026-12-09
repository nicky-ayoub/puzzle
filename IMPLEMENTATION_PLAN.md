# Puzzle Implementation Plan

This plan covers the remaining UX work after the current baseline. Items should
be implemented one at a time in the order below. Animation and sound are kept
as future potential work and are not part of the active sequence.

## 1. Pre-puzzle image selection

Status: Implemented.

Add a start screen or initial image-picker state so a player can choose a
catalog image before the first puzzle begins.

- Reuse the existing sorted catalog and supported-image discovery.
- Preserve `--image` and `PUZZLE_IMAGE_DIR` as defaults and automation inputs.
- Present the bundled catalog in a keyboard-, mouse-, and touch-accessible view.
- Starting a puzzle from the picker should create a fresh board with the
  selected image and current difficulty.
- Preserve access to the existing post-win and pause-menu image pickers.

Likely areas:
- `frontend/fyne/fyne.go`
- `application/controller.go`
- `application/state.go`
- `catalog/catalog.go`

Done when: A player can open the application, select an image, and start its
puzzle without using command-line flags.

## 2. Reference-image preview

Status: Implemented.

Add a compact completed-image preview that helps players compare tiles with
the solved image without obscuring the board.

- Use the current source image and preserve its aspect ratio.
- Support a hold-to-preview `Space` action and/or a menu toggle.
- Add a clear, reversible preview state to the application snapshot.
- Scale the preview according to available frontend geometry.
- Use the same board and viewport geometry helpers where possible.

Likely areas:
- `application/controller.go`
- `application/state.go`
- `frontend/fyne/fyne.go`
- Fyne tests covering geometry or preview state

Done when: Players can reference the completed image while it remains separate
from and non-obscuring to the puzzle board.

## 3. Invalid-move and keyboard feedback

Status: Implemented.

Make rejected actions consistently visible without blocking input or changing
board state.

- Reuse short visual invalid-action feedback for non-adjacent slider clicks.
- Add equivalent feedback for arrow-key attempts that move outside the board.
- Decide whether classic mode needs an invalid-selection rule. A same-tile
  second selection and selection of no tile are likely candidates.
- Route frontend feedback through the existing application invalid-state
  mechanism rather than mutating rendered state directly.
- Ensure feedback automatically expires and does not leave the board looking
  permanently selected or invalid.

Likely areas:
- `application/controller.go`
- `application/state.go`
- `core/core.go`
- `frontend/fyne/fyne.go`
- Existing application, core, and Fyne tests

Done when: Every rejected slider or classic action produces a clear,
short-lived indication that the input was received.

## 4. Classic selection guidance

Status: Implemented prompt guidance; swap animation deferred to future polish.

Improve the feedback shown after a player selects the first classic-mode tile.

- Add a clear prompt or status text explaining that another tile is required.
- Keep the existing selected-tile outline and scaling behavior.
- Clear the prompt and selection when starting, restarting, changing images,
  changing difficulty, pausing, or winning.
- Add a short, skippable swap transition only if it can preserve immediate
  input correctness and current board state.

Likely areas:
- `application/controller.go`
- `application/state.go`
- `frontend/fyne/fyne.go`
- Core classic-selection tests

Done when: Players can always tell whether they have selected a tile and what
action is expected next.

## 5. Local best-score tracking

Status: Implemented.

Persist and display personal best results after the core UX work is complete.

- Store best move count and elapsed time per image, game mode, and board size.
- Keep data in a local player-owned location.
- Use an application/session package or dedicated local data package.
- Add a versioned, bounded, and corrupt-data-safe storage format.
- Record a result only for completed puzzles.
- Display personal bests on the result screen and tolerate missing records.

Likely areas:
- `application/controller.go`
- `application/state.go`
- `session/` or a new local score package
- `frontend/fyne/fyne.go`
- Best-score storage and application tests

Done when: Completed puzzles can update, preserve, and display local personal
bests for the matching image, mode, and board size.

## Future potential work

### 6. Animation and sound

This is intentionally not part of the active implementation sequence.

- Animate slider tile movement and classic tile swaps.
- Add optional tile, selection, invalid-action, and completion sounds.
- Add a setting that disables audio.
- Keep animations short, skippable, and independent of board correctness.
- Ensure audio and animation preferences remain local and do not affect tests
  or headless operation.

Revisit after pre-puzzle selection, reference preview, invalid feedback,
classic selection guidance, and best-score tracking are complete.

## Iteration workflow

For each active step:

1. Inspect the smallest relevant set of application, core, session, and Fyne
   surfaces.
2. Add focused tests for changed behavior before or alongside implementation.
3. Keep state mutations in the controller or core; keep Fyne responsible for
   rendering and input translation.
4. Run `gofmt`, `go test ./...`, and `make lint`.
5. Update [UX_ROADMAP.md](UX_ROADMAP.md) checkboxes and this plan if scope
   or completion details change.
