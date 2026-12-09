# Puzzle UX Roadmap

This roadmap tracks gameplay and usability improvements. Work from the top down unless a later item is needed to support an earlier one.

## Current Baseline

- [x] Configurable image path through `--image`, with the first catalog image as the default
- [x] Configurable board size through `--rows`, `--cols`, and `--size`
- [x] Slider and classic game modes
- [x] Classic-mode tile selection and visual highlight
- [x] Rounded outline highlights classic tiles outside their solved positions
- [x] Aspect-ratio-preserving image scaling
- [x] Automatic viewport-based downscaling for windowed and fullscreen modes
- [x] Initial window uses the available display size for fit scaling
- [x] Natural-size rendering when upscaling is unavailable
- [x] F11 fullscreen toggle
- [x] Post-win replay and next-image actions
- [x] In-game image selection from the pause menu

## Priority 1: Replayability

### 1. Post-win action menu

- [x] Replace the passive solved-image screen with an interactive result screen.
- [x] Show `Next image` and `Replay` actions.
- [x] Add a `Quit` action to the result screen.
- [x] Show the final move count and elapsed time when those systems exist.
- [x] Allow keyboard and mouse selection.

**Done when:** A player can solve a puzzle and immediately start another puzzle without restarting the application.

### 2. In-game image picker

- [x] Discover available images from a configurable top-level folder.
- [x] Display a simple image list.
- [x] Allow selecting an image before starting a puzzle.
- [x] Allow changing images from the post-win and pause menus.
- [x] Keep `--image` as a useful default/automation option.

**Done when:** A player can choose among the bundled images without using the command line.

### 3. Restart and next-image shortcuts

- [x] `R` restarts the current image with a fresh board.
- [x] `N` starts the next image.
- [x] `Escape` opens the pause/menu screen.
- [x] Clear selection and reset timers when starting a new board.

**Done when:** Players can recover from a poor shuffle or move to a new image with one obvious key.

## Priority 2: Core Playability

### 4. Mouse controls for slider mode

- [x] Click an adjacent tile to move it into the empty slot.
- [x] Support mouse dragging or swiping across the board.
- [x] Preserve keyboard controls.
- [x] Reject non-adjacent clicks with visible feedback.

**Done when:** A desktop player can complete slider mode without a keyboard or touch screen.

### 5. Move counter and timer

- [x] Count valid slider moves and classic swaps.
- [x] Start the timer on the first player action.
- [x] Stop the timer on completion and pause it in menus.
- [x] Display moves and elapsed time during play.

**Done when:** Players can understand and compare their performance.

### 6. Pause and menu overlay

- [x] Add Resume, Restart, Choose Image, and Quit actions.
- [x] Pause the timer and input while the menu is open.
- [x] Make the menu usable with keyboard, mouse, and touch.

**Done when:** The player can safely pause or change game settings without closing the application.

### 7. Difficulty presets

- [x] Add presets such as Easy (`3x3`), Normal (`4x4`), Hard (`5x5`), and Expert (`6x6`).
- [x] Expose presets in the in-game menu.
- [x] Keep explicit row/column command-line options for advanced use.
- [x] Ensure every generated slider board is solvable.

**Done when:** New players can choose a difficulty without knowing board-size flags.

## Priority 3: Guidance and Feedback

### 8. Reference-image toggle

- [x] Add a small completed-image preview.
- [x] Allow holding `Space` or toggling the preview from the menu.
- [x] Keep the preview from obscuring the board.
- [x] Scale the preview without distorting the image.

**Done when:** Players can reference the original image while solving.

### 9. Invalid-move feedback

- [x] Give feedback when a slider move is impossible.
- [x] Give feedback when a classic selection is invalid.
- [x] Use a short visual response first; make sound optional.
- [x] Avoid blocking input or changing the board on invalid actions.

Slider clicks on non-adjacent tiles currently show a brief visual highlight.
Keyboard attempts to move beyond the board show the same brief red highlight.
Classic mode permits swapping any two distinct tiles; selecting the already-
selected tile cancels the selection and is not reported as invalid.

**Done when:** Every rejected action gives a clear indication that the input was received.

### 10. Stronger selection and focus feedback

- [x] Keep the selected classic tile clearly outlined.
- [x] Show a prompt after the first selection.
- [ ] Add a brief swap animation or transition.
- [x] Ensure the highlight remains correct when the board is scaled.

**Done when:** Players can always tell which tile is selected and what the next action should be.

## Priority 4: Polish

### Scaling constraints

- Images preserve their aspect ratio and are never upscaled beyond their natural resolution.
- Images larger than the current viewport automatically fit within both dimensions.
- Images that already fit remain at their natural size, including in fullscreen mode.
- Scaling and input hit-testing use the same viewport geometry.
- Separate width, height, and no-scaling modes are intentionally not exposed.

### 11. Animation and sound

- [ ] Animate slider movement and classic swaps.
- [ ] Add optional tile, selection, and completion sounds.
- [ ] Add a setting to disable audio.
- [ ] Keep animations short and skippable.

**Done when:** Actions feel responsive and rewarding without slowing down repeated play.

### 12. Best-score tracking

- [x] Store best time and move count per image, mode, and board size.
- [x] Display personal bests on the result screen.
- [x] Keep storage local to the player.
- [x] Handle missing or corrupt score data gracefully.

**Done when:** Players have a reason to replay completed images and improve their performance.

## Suggested Implementation Order

1. Allow choosing an image before the first puzzle starts.
2. Add a non-obscuring reference-image preview and toggle.
3. Give consistent feedback for invalid keyboard moves; define invalid classic
   selections if the rules need them.
4. Add a classic-selection prompt and brief tile-swap animations.
5. Track and display local best scores.

## Future Potential Work

6. Add optional, configurable game sounds and animations after the active UX
   and replayability work is complete.
