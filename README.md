# Puzzle

A picture puzzle game written in Go with a Fyne desktop interface. Play a
sliding puzzle, swap tiles in classic mode, or rotate tiles to restore the
picture.

## Requirements

- Go 1.26 or newer
- Fyne v2 (managed through Go modules)

## Run

```sh
go run .
```

## Build and release

Run `make test` and `make lint` before releasing. Create an exact Git tag for
the release (for example, `v1.0.0`) and run:

```sh
make release
```

The target reruns tests and lint checks, then creates a platform-specific binary
in `dist/`. The version comes from the current exact Git tag and the release
date defaults to the current UTC date. Both can be provided explicitly:

```sh
make release VERSION=v1.0.0 RELEASE_DATE=2026-12-09
```

`make build` builds the local `puzzle` executable with the same version
metadata. Untagged development builds show `development` as their version.

By default, the game loads the first supported image in the sorted `assets/`
catalog and starts a 5x5 slider puzzle. Choose an image and board settings on
the command line:

```sh
go run . --image /path/to/image.jpg --rows 4 --cols 5 --game classic
```

Available flags:

| Flag | Purpose | Default |
| --- | --- | --- |
| `--image` | Image file to puzzle; if omitted, uses the first catalog image | first image |
| `--image-dir` | Top-level directory used by the image picker and Next Image | `assets` |
| `--rows` | Number of board rows (3–15) | `5` |
| `--cols` | Number of board columns (3–15) | `5` |
| `--size` | Square board size; overrides `--rows` and `--cols` | unset |
| `--game` | Game mode: `slider`, `classic`, or `rotate` | `slider` |

`PUZZLE_IMAGE_DIR`, `PUZZLE_ROWS`, `PUZZLE_COLS`, `PUZZLE_SIZE`, and
`PUZZLE_GAME` can provide corresponding environment settings and override the
matching flags. `PUZZLE_SIZE` overrides both row and column values. The image
directory contains supported image files at its top level; files are
discovered in sorted order.

## Controls

- **Slider:** Click an adjacent tile, drag/swipe on the board, or use the arrow
  keys to move tiles.
- **Classic:** Click one tile and then another to swap them.
- **Rotate:** Click a tile to rotate it clockwise by 90 degrees.
- **R:** Restart the current image.
- **N:** Start a puzzle with the next catalog image.
- **Escape:** Pause, resume, or return from the image picker.
- **Space:** Toggle the completed-image reference preview.
- **F11:** Toggle fullscreen.
- **Q:** Quit during play or from the pause menu.

The pause menu also provides image selection and four difficulty presets:
Easy (3x3), Normal (4x4), Hard (5x5), and Expert (6x6). Choosing a preset
immediately starts a fresh puzzle with the current image and game mode.
After a win, use the header actions to replay, move to the next image, or quit.

When no `--image` is specified, the application first shows the catalog image
picker. Select an image and choose `Start puzzle` to begin.

Completed puzzles record local personal bests by image, game mode, and board
size. Records are stored in the operating system's user configuration directory
under `puzzle/best_scores.json`; missing or corrupt records are ignored safely.
Personal-best identity follows unchanged image contents across supported moves
and renames. Existing absolute-path records remain compatible and migrate to the
stable identity after an update.
Concurrent puzzle processes serialize personal-best updates, preserving each
process's independent completion results.

Score storage is platform-local under the operating system user configuration
directory:
Unix-like systems commonly use `~/.config/puzzle/best_scores.json`, macOS uses
the platform user configuration location, and Windows uses the Windows user
configuration location. The format remains versioned JSON. Writes use atomic
replacement and process-safe locking, then clean stale score temporary files.

## Image scaling

The board preserves the source image's aspect ratio and is never enlarged
beyond its natural resolution. Larger images are scaled down to fit the
available window or fullscreen content area. The window initially uses the
primary display's reported dimensions (or 1000x760 if unavailable); F11
switches between windowed and fullscreen modes.
