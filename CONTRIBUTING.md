# Contributing to UpUpa

Thank you for contributing to **UpUpa**! Please follow these guidelines to keep the codebase modular, clean, and consistent.

## Project Structure
- `upupa_backend/`: Go backend service (HTTP API, store, collections, auth, storage, realtime, CLI).
- `upupa_frontend/`: Cross-platform Flutter admin dashboard.
- `upupa_dart/`, `upupa_golang/`, `upupa_javascript/`: Client SDKs.
- `upupa_docs/`: Sphinx documentation.

## Workflow
1. Branch off `heuristic` (or create a feature branch from it).
2. Keep changes modular and scoped to the relevant package/feature without altering unrelated directory structure.
3. Run tests and verify builds before opening a pull request:
    - **Backend:** `go test ./...` and `go run cmd/*.go serve` inside `upupa_backend/`
    - **Dart SDK:** `dart test` inside `upupa_dart/`
    - **Frontend:** `flutter analyze` and `flutter test` inside `upupa_frontend/`

## Commit & Release Style
- Use Conventional Commits (e.g., `feat(collections): ...`, `fix(frontend): ...`, `docs: ...`).
- Update `VERSION` and `CHANGELOG.md` when preparing a release.