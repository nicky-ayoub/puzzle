# Architectural Improvement Plan

This list replaces the completed feature plan. Work is prioritized by direct
effect on the player, followed by maintainability and future safety. Complete
items in priority order unless a smaller foundational change is needed first.

## 1. Make personal-best persistence reliable

This is the highest-impact improvement because it affects replay progress and
can silently lose or misreport a player's result.

Status: Implemented explicit recovery and error reporting.

- Preserve the explicit differences between corrupt JSON, missing files,
  permission errors, disk failures, and successful updates.
- Add a user-visible or consistently logged persistence failure path.
- Prevent malformed or partially written records from corrupting valid state.
- Add tests for read-only directories, write failures, interrupted writes,
  invalid field values, and unsupported versions.
- Do not record a result until the completion and persistence rules are
  unambiguous.

Primary areas:
- `scores/scores.go`
- `application/controller.go`
- Application and score tests

Done when: Gameplay continues safely and users are never shown a success-shaped
result for a score that could not be saved.

## 2. Use stable personal-best identities

Status: Implemented content-derived identities with legacy migration.

Absolute image paths are not durable identifiers because moving, renaming, or
reinstalling an image directory can separate a user from previous records.

- Define a stable identity strategy per catalog entry.
- Consider content-derived hashes when image contents should define identity.
- Consider a catalog-relative path for bundled image stability.
- Preserve compatibility with existing absolute-path records if migration is
  needed.
- Include mode and dimensions in the identity deterministically.

Primary areas:
- `scores/scores.go`
- `catalog/catalog.go`
- `session/session.go`

Done when: A user's personal best follows the intended image across supported
directory moves and bundled-file changes.

## 3. Protect score updates across concurrent processes

Status: Implemented bounded process-safe locking around update transactions.

Read-modify-write operations can lose records if two puzzle instances finish at
once.

- Add process-safe locking or serialize updates around load, compare, and save.
- Retain bounded atomic writes.
- Add a concurrent-update test or integration test.
- Decide whether a stale in-memory best should be refreshed after external
  updates.

Primary areas:
- `scores/scores.go`
- Score tests

Done when: Concurrent completions cannot silently overwrite one another's
personal best.

## 4. Make state snapshots side-effect free

Status: Implemented explicit transient-state refresh.

`State()` currently can expire invalid-feedback state inside the snapshot
builder. Rendering should not mutate controller state.

- Move invalid-feedback expiration out of `NewState`.
- Have the controller or transient refresh loop own expiration.
- Keep snapshots copy-based and read-only.
- Clarify whether transient state is represented by active timestamps or
  polled flags.

Primary areas:
- `application/state.go`
- `application/controller.go`
- Fyne transient refresh logic

Done when: Calling `Controller.State()` repeatedly has no behavioral side
effects.

## 5. Split oversized frontend responsibilities

Status: Split board, menu, and reusable component responsibilities into focused Fyne files.

The Fyne file combines startup, application shell, menus, keyboard/pointer
input, rendering, timers, overlays, and board hit-testing.

- Extract the custom board widget and renderer.
- Extract image-picker and pause/result menu builders.
- Extract reusable preview and status components.
- Keep Fyne types out of the controller and core.
- Preserve shared viewport and hit-testing helpers.

Primary areas:
- `frontend/fyne/fyne.go`
- New focused Fyne implementation files
- Fyne tests

Done when: A developer can change one UI surface without reading or editing
unrelated Fyne behavior.

## 6. Reduce controller breadth

Status: Added a narrow score-store interface and extracted timer behavior.

The controller currently owns gameplay, timers, phases, selection, preview,
invalid feedback, sessions, and scores.

- Introduce narrow interfaces for score persistence.
- Separate timer/elapsed behavior from puzzle command routing.
- Consider dedicated session or UI-state components for large additions.
- Keep the controller as the command/application boundary.

Primary areas:
- `application/controller.go`
- `application/state.go`
- `scores/scores.go`

Done when: Controller fields and methods can be grouped by clear responsibilities
and persistence can be substituted in tests without defaulting silently.

## 7. Add synchronization and thread ownership documentation

Status: Documented UI-thread/controller/persistence ownership and added snapshot race coverage.

Fyne callbacks, refresh timers, and score persistence may execute around UI
updates or disk operations.

- Document which goroutines may call controller methods and Fyne APIs.
- Route UI mutations through Fyne's UI thread helper consistently.
- Guard or eliminate shared controller state where concurrent access is possible.
- Add a race-sensitive test strategy for refresh and transient timers.

Primary areas:
- `frontend/fyne/fyne.go`
- `application/controller.go`

Done when: The UI-thread and background-thread ownership rules are explicit
and no stateful callback depends on accidental timing.

## 8. Improve cross-platform persistence guarantees

Status: Implemented platform-specific atomic replacement and stale temporary cleanup.

Atomic replacement behavior and user config paths vary across operating
systems.

- Verify Windows replacement semantics and file permissions.
- Use platform-appropriate file locking if cross-process updates are added.
- Validate that score directory creation and temporary-file cleanup are reliable.
- Document storage and migration behavior for each supported platform.

Primary areas:
- `scores/scores.go`
- Architecture and README documentation

Done when: Score storage behaves consistently across supported desktop
platforms and leaves no temporary files or partial JSON.
