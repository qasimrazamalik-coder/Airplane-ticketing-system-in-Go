# Architecture

- `cmd/ats` wires the application and starts the console UI.
- `internal/model` contains domain records and enums.
- `internal/auth`, `internal/flight`, and `internal/booking` contain business rules.
- `internal/store` persists JSON-lines data with robust malformed-file errors.
- `internal/pricing` and `internal/payment` isolate fare and receipt logic.
- `internal/logx` writes timestamped events to a log file.

The code uses Go's standard library, slices, explicit errors, and small services with clear dependencies.

