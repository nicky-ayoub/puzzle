# Architecture

## Overview

The application currently has one GUI frontend: Fyne. The entry point in
`main.go` resolves command-line and environment configuration, creates a
session and application controller, then starts the Fyne window.

The controller owns application-level game operations and exposes a state
snapshot to the frontend. The frontend translates Fyne input events into
controller commands and renders that snapshot; it does not call puzzle
mutation methods directly.

## Package boundaries

- `core` defines puzzle state, tile movement, game modes, win detection, and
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
- `scores` stores and compares versioned local personal-best records.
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
move/time information, phase, selection, and temporary invalid-move feedback.

## Fyne frontend

`frontend/fyne` uses a custom board widget and renderer to fit the image and
tiles within the available content area without upscaling. The same geometry
is used for pointer hit-testing. Fyne buttons and menus handle pause, image
selection, difficulty presets, and win actions. The frontend refreshes the
board and timer display periodically and handles F11 through Fyne's
fullscreen window API.

## Image handling

Image decoding and slicing live in `assetloader`; the reusable
`imagedata.ImageSet` contract is independent of both the loader and any game.
Puzzle rules consume that prepared image and tile data. The catalog searches
the configured directory's top level and sorts supported images for
predictable defaults and Next Image behavior.
