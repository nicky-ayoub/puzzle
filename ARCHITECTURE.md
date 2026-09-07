# Architecture

## Direction

The application is being prepared for multiple GUI frontends, currently Ebiten and eventually Fyne. The application controller is the sole owner of mutable gameplay state. Frontends translate toolkit events into controller operations and render controller state; they do not mutate the puzzle directly.

## Boundaries

- `core` owns puzzle rules, board state, moves, and win detection.
- `assetloader` owns image decoding and tile slicing.
- `catalog` owns discovery and ordering of available image files.
- `session` owns creation and replacement of the current puzzle from catalog selections.
- `view.Controller` currently owns application gameplay state. It is a transitional location; it may move to `application` when the Fyne frontend is introduced.
- `view/ui` owns Ebiten input translation, rendering, window lifecycle, and toolkit-specific gesture state.

## Controller Rules

- All gameplay mutations go through the controller.
- The frontend may read controller state for rendering but must not call `core.Play` mutation methods.
- Timer, pause, image selection, replay, next-image, selection, and win transitions belong to the controller.
- Rendering-only concerns such as window geometry and transient animation deadlines remain in the frontend.

## Asset Rules

Image files are loaded and sliced outside `core`. Core receives already loaded image assets when constructing a play. This keeps filesystem and image decoding concerns out of puzzle rules and allows future frontends to use the same application behavior with different resource adapters.

## Migration Sequence

1. Make the controller the authoritative owner of gameplay state and route every Ebiten input path through it.
2. Extract image loading and slicing behind the `assets` package.
3. Replace public mutable state with read-only snapshots or accessors.
4. Move the controller into an application package and add a Fyne adapter.
