# Changelog

## [0.7.8] - 2026-12-09

### Changed

- Aligned `upupa_dart` (`UpupaClient`, `AuthService`, `CollectionService`, `RecordService`) with `/api/v1` API endpoints.
- Switched update operations to `PATCH` (`sendPatch` and `/api/v1/...` routes) and added `expand` and `batch` support in `RecordService`.
- Updated `upupa_dart` unit and mock tests (`auth_service_test.dart`, `collection_service_test.dart`, `service_test.dart`) to match `/api/v1` paths, `PATCH` requests, and model fields.

## [0.1.0] - 2026-11-05

### Added

- **Core Client & Architecture**:
    - Initialized `upupa_dart` SDK structure to integrate with the Hedeh Go-based backend API.
    - Implemented core HTTP client (`UpupaClient`) and request/response handling.
    - Added robust exception handling (`exceptions.dart`) and local authentication state management
      (`auth_store.dart`).

- **Services & Models**:
    - Implemented `BaseService` as a foundation for API services.
    - Developed `AuthService` for handling authentication workflows.
    - Developed `RecordService` supporting comprehensive CRUD operations (`getList`, `getOne`,
      `create`, `update`, `delete`) with strict payload wrapping (`{"data": {...}}` for updates) and
      query parameter support.
    - Added core data models for `Collection` and `Record`.

- **Testing**:
    - Integrated comprehensive unit test suites using `http.testing` with `MockClient` to verify
      request construction and response parsing without requiring a live server.