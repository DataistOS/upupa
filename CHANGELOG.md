# Changelog

## [0.9.0] - 2026-12-10

### Added
- **Workspace Verification**: Added `checks.sh` to run static analysis and test suites across `upupa_backend`, `upupa_frontend`, and `upupa_dart`.
- **Go Backend Tests (`upupa_backend`)**: Added unit and integration tests covering `cmd` (`main`, `serve`), `auth` (`handlers`, `impersonate`, `mfa`, `oauth`, `otp`), `backup`, `collections` (`batch`, collection types/rules, `handlers`, `indexes`, `rules`, `transfer`, and all field types), `cron`, `hooks`, `mailer`, `migrations`, `profile`, `realtime`, `storage`, `store`, and `pkg` (`auth`, `models`).
- **Flutter Frontend Tests (`upupa_frontend`)**: Added unit and widget tests for `auth`, `collections` (models, pages, services, and field/form/list widgets), `logs`, `settings`, and `main`.
- **Dart SDK Tests (`upupa_dart`)**: Expanded test suite coverage across client, auth store, exceptions, models, and services (`auth`, `base`, `collection`, `record`, `realtime`, `storage`).

### Changed
- **Version Bump**: Updated `VERSION` to `0.9.0` and updated dependency configurations in `upupa_dart/pubspec.yaml` and `upupa_frontend/pubspec.yaml`.
- **Backend & SDK Updates**: Updated collection index handling (`upupa_backend/internal/features/collections/indexes.go`), realtime handlers and hub (`upupa_backend/internal/features/realtime/handlers.go`, `hub.go`), and Dart client/field model updates (`upupa_dart/lib/src/client.dart`, `upupa_dart/lib/src/models/field.dart`).

### Fixed
- **Flutter UI & Widget Tests**: Fixed layout/overflow and widget test expectations across `profile_screen.dart`, `collection_list_screen.dart`, auth screens (`register_screen_test.dart`, etc.), and collection screens (`collection_rules_screen_test.dart`, `collection_schema_screen_test.dart`, `record_detail_screen_test.dart`, `record_list_screen_test.dart`).

## [0.6.5] - 2026-12-05

### Added
- Added `CONTRIBUTING.md` with project structure, workflow, and test/release conventions.
- Added `LICENSE` to the repository root.

### Changed
- Bumped project version in `VERSION` to `0.6.5`.

## [0.6.4] - 2026-12-05

### Added
- **Schema Transfer API (`upupa_backend`):** Added `POST /api/v1/collections/export` and `POST /api/v1/collections/import` in `internal/features/collections/transfer.go` with topological dependency sorting for `relation` fields, relation ID/name mapping, `dryRun` preview mode, and optional `deleteMissing` cleanup.
- **Flutter Admin Export & Import UI (`upupa_frontend`):** Added `CollectionTransferService`, `ExportCollectionsScreen` (collection selection, `Select all`, formatted JSON preview, and copy support), and `ImportCollectionsScreen` (JSON input, dry-run preview, and import summary).
- **Settings & Routing Integration:** Added the **Schema Export & Import** card in `SettingsScreen` and registered `/settings/export` and `/settings/import` routes in `lib/main.dart`.

### Changed
- Bumped project version in `VERSION` to `0.6.4`.
- Updated collection handlers, server routing (`cmd/main.go`), and frontend dependencies (`pubspec.yaml`) to support schema transfer workflows.

## [v0.6.0] - 2026-04-05

### Added
- **Sphinx Documentation Setup**: Initialized professional documentation structure inside `upupa_docs/` with support for Markdown (`myst_parser`) and reStructuredText.
- **RTL & Persian Typography**: Implemented custom CSS overrides (`custom.css`) to support complete Right-to-Left (RTL) layout, Vazirmatn typography, and proper alignment for menus and contents.
- **Dark Theme Integration**: Styled the documentation theme to seamlessly match the project's signature dark color palette (`#1a1b26`).
- **Dynamic Versioning**: Configured Sphinx to automatically read the release version directly from the project's version tracker.
- **Interactive Version Flyout**: Positioned and styled the version and branch selection menu at the bottom-left corner with full RTL compatibility.

### Maintenance
- Updated `.gitignore` to exclude Sphinx build artifacts (`upupa_docs/build/`) and temporary files.
- Added initial user guides including the `dart-sdk.rst` documentation for `upupa_dart`.

## [0.5.1] - 2026-11-09

### Added
- **Backend (`upupa_backend`)**:
  - Implemented OTP request and login handlers (`otp.go`).
  - Added MFA setup and verification endpoints (`mfa.go`).
  - Integrated admin user impersonation handler (`impersonate.go`).
  - Added OAuth authentication routing and provider configuration (`oauth.go`).
  - Updated JSON encoder patterns across all auth handlers.

- **Dart SDK (`upupa_dart`)**:
  - Enhanced `AuthService` and `AuthStore` to support advanced authentication flows.
  - Added comprehensive unit tests for authentication services (`auth_service_test.dart`).
  - Updated collection service error handling and type-safety definitions.

- **Flutter Frontend (`upupa_frontend`)**:
  - Created OTP login form widget (`otp_login_form.dart`).
  - Added MFA setup and QR code configuration screen (`mfa_setup_screen.dart`).
  - Developed admin users management and impersonation screen (`admin_users_screen.dart`).
  - Updated navigation routes in `main.dart` for seamless access to security features.

## [v0.5.0] - 2026-11-08

### Added
- **Backend Modular Fields:** Implemented 13 distinct modular field types (bool, date, file, geopoint, json, number, relation, select, text, etc.) with a clean factory pattern under `upupa_backend/internal/features/collections/fields/`.
- **Frontend Field Widgets:** Created modular UI form widgets corresponding to all 13 field types in `upupa_frontend/lib/features/collections/widgets/fields/`.
- **`upupa_dart` SDK Enhancement:**
    - Fully implemented `CollectionService` and `RecordService` inside the SDK.
    - Added robust data models (`Field`, `Rule`, `Collection`, `Record`).
    - Added unit tests (`collection_service_test.dart`) using `http/testing`.
- **Docker Support:**
    - Added a multi-stage `Dockerfile` to compile both Flutter Web frontend and Go backend into a single unified container image.
    - Added `docker-compose.yaml` for seamless multi-container or single-stack orchestration.

### Changed
- Refactored `record_form.dart` and `collection_schema_screen.dart` to leverage the new modular field widgets and SDK services.
- Bumped project version to `0.5.0`.

## [0.1.1] - 2026-07-04

### Added
- Automated GitHub Actions release pipeline (`release.yml`).
- Integrated version tracking and automated build processes.

### Changed
- Updated `VERSION` to 0.1.1.
- Updated `upupa_frontend/pubspec.yaml` to version 0.1.1.