# Architecture

## Overview

The application currently has one GUI frontend: Fyne. The entry point in
`main.go` resolves command-line and environment configuration, creates a
session and application controller, then starts the Fyne window.

The controller owns application-level game operations and exposes a state
snapshot to the frontend. The frontend translates Fyne input events into
controller commands and renders that snapshot; it does not call puzzle
mutation methods directly.

UI state is kept at the application boundary while puzzle mutations remain in
`core` and session lifecycle operations remain in `session`. Persistence for
personal results is isolated in `scores`.

## Package boundaries

- `core` defines puzzle state, tile movement/rotation, game modes, win detection, and
  solvable slider-board generation.
- `imagedata` defines the prepared image-and-tiles contract shared by games
  and image sources.
- `assetloader` decodes image files and slices them into tiles.
- `catalog` discovers supported image files and provides sorted image
  selection.
- `session` combines the catalog, image assets, and board settings to create
  and replace the current puzzle. It preserves the current image and mode when
  the board size changes.
- `application` owns the controller, game phase, timer, selection and invalid
  move state. It exposes a rendering snapshot through `State()`.
- `scores` stores and compares versioned local personal-best records. It does
  not depend on Fyne or application state.
- `frontend/fyne` owns the Fyne window, keyboard and pointer input, layout,
  rendering, menus, and fullscreen behavior.

## State and command flow

1. `main` parses `--image`, `--image-dir`, `--rows`, `--cols`, `--size`, and
   `--game`, along with the supported `PUZZLE_*` environment variables.
2. `session.New` loads the image catalog, selects the requested or default
   image, asks `assetloader` to decode and slice it into `imagedata.ImageSet`,
   and passes that data to `core` to create a `core.Play`.
3. `application.Controller` owns the session and routes game operations such
   as moves, pause/resume, replay, image selection, and board-size changes.
   Difficulty changes are accepted while paused and start a fresh board.
4. The Fyne frontend reads `Controller.State()` to render the board and
   feedback. Its UI commands call controller methods rather than mutating
   `core.Play` directly.

The state snapshot copies the board table and tile slice before returning
them. It also exposes the source and tile images, board dimensions, mode,
move/time information, phase, selection, preview, prompt, and temporary
invalid-move feedback. The snapshot includes personal best move count and
elapsed time for the current image, mode, and board size.
Snapshot construction is read-only: repeated `Controller.State()` calls do not
clear transient feedback. Invalid-feedback expiration is explicit through
`RefreshTransientState`, owned by the controller and invoked by the Fyne
transient refresh timer.

## Thread ownership

- Fyne window callbacks, widget mutations, and `Controller` mutations are
  application/UI-thread work. Fyne callbacks that originate from timers or
  refresh loops enter the UI thread through `fyne.Do`.
- The refresh ticker goroutine only waits for ticks and submits UI work through
  `fyne.Do`; it does not mutate controller or widget state directly.
- Persistent score operations may perform disk I/O and process locking inside
  `scores.Store.Update`; controller methods wait for that result and expose any
  persistence error in the state snapshot.
- Window-close signals stop the refresh loop and transient timer. Callbacks
  re-check `refreshStop` before UI work.
- `Controller.State()` returns copied board/table/tile snapshot data and does
  not mutate transient or gameplay state.

Race-sensitive verification uses `go test -race ./...`, especially for
concurrent snapshot reads and score-store updates. It also validates the
refresh/ticker and transient-timer shutdown paths.

Application phases are:

- `PhasePlaying`: normal puzzle input is enabled.
- `PhasePaused`: the timer is stopped and the pause menu is shown.
- `PhaseChoosingImage`: the player is changing images from a paused game.
- `PhaseChoosingInitialImage`: startup waits for a catalog image selection.
- `PhaseWon`: the board is solved and result actions are shown.

The controller depends on a narrow `application.ScoreStore` interface for
personal-best reads and updates. The default implementation remains
`scores.Store`, while tests can substitute a fake store. Elapsed gameplay
timing is owned by the package-local `playTimer` component, keeping
start/pause/resume/reset behavior separate from puzzle command routing.

Selection and preview state are session/UI preferences owned by the controller.
Starting, replaying, changing images, changing size, pausing, or completing a
puzzle resets or restores this state according to the current phase.

## Fyne frontend

`frontend/fyne` uses a custom board widget and renderer to fit the image and
tiles within the available content area without upscaling. The same geometry
is used for pointer hit-testing. Fyne buttons and menus handle pause, image
selection, difficulty presets, and win actions. The frontend refreshes the
board and timer display periodically and handles F11 through Fyne's
fullscreen window API.

Rotate mode keeps every tile in its solved grid position and exposes a
quarter-turn orientation per tile. A tap rotates that tile clockwise; the
renderer applies the orientation while preserving the existing board geometry.

The Fyne implementation is split by responsibility:
`board.go` owns board geometry, hit-testing, and rendering;
`menus.go` owns pause, image-picker, and overlay menu construction;
`components.go` owns preview labels and status text; and `fyne.go` owns UI
startup, application shell state, input routing, and refresh orchestration.

The board renderer derives all tile placement from the state snapshot and
viewport geometry. Transient invalid feedback and the solved-image banner use
scheduled refreshes so they expire without replacing the board state. Fyne
callbacks should only translate events into controller commands and render the
returned snapshot; puzzle or persistence mutations should not occur in widgets
or custom renderers.

The reference preview is a separate non-obscuring side panel with
aspect-preserving image containment. It is toggleable with Space or the
header button and is hidden outside the playing phase.

## Image handling

Image decoding and slicing live in `assetloader`; the reusable
`imagedata.ImageSet` contract is independent of both the loader and any game.
Puzzle rules consume that prepared image and tile data. The catalog searches
the configured directory's top level and sorts supported images for
predictable defaults and Next Image behavior.

## Personal-best persistence

The `scores` package stores versioned JSON records at
`<user config>/puzzle/best_scores.json`. A record key identifies an image,
game mode, and board dimensions. The store retains the best move count, with
elapsed time as a tie-breaker.

For existing image files, the image component of a record key is derived from
the SHA-256 of the file contents. Moving or renaming an unchanged image therefore
preserves its personal best. Legacy absolute-image-path keys are still recognized
and migrated into stable content keys when the result is next updated. Mode and
board dimensions remain part of every deterministic key.

Writes are performed through a temporary file and atomic rename. Corrupt JSON
or missing files are handled without blocking gameplay. Missing records simply
produce no personal best.

The controller loads the current record when it creates or replaces a puzzle
and updates the record only after a completed puzzle. Persistence and Fyne
errors should remain distinguishable from normal gameplay and be surfaced
through logging or UI feedback rather than silently treated as success.

Score updates hold a bounded OS advisory lock for the full load, compare,
and atomic-write transaction. This prevents separate puzzle processes from
losing unrelated records or overwriting each other's better result.

## Cross-platform persistence

Personal bests are stored at `os.UserConfigDir()/puzzle/best_scores.json`.
On Unix-like systems this is typically `~/.config/puzzle/best_scores.json`;
macOS and Windows use their platform user-config locations. The
format is versioned JSON, and absolute-path keys remain readable as a legacy
migration.

Writes use a locked update directory, a temporary `.best_scores-*.json` file,
sync/close, and a platform-specific atomic replacement:
Unix-like systems use `rename`, while Windows uses `MoveFileEx` with replace
and write-through flags. Stale score-temporary files are removed while the
score lock is held; unrelated files and the advisory `.lock` file are preserved.
