## ADDED Requirements

### Requirement: StringName Conversions Release Intermediate Buffers
`StringName.AsString` SHALL return a caller-owned `String` and SHALL destroy the temporary `PackedByteArray` used to convert the name; `StringName.ToUtf8` SHALL destroy the `String` it creates. Neither conversion SHALL retain engine buffer allocations after returning.

#### Scenario: Repeated conversions do not accumulate engine memory
- **WHEN** a caller invokes `StringName.AsString()` or `StringName.ToUtf8()` repeatedly on the same name
- **THEN** each returned value is valid and the temporary buffer is released before the conversion returns, so static engine memory does not grow with iteration count

#### Scenario: AsString returns a caller-owned String
- **WHEN** a caller converts a `StringName` via `AsString()` and then destroys the returned `String`
- **THEN** the returned `String` remains usable until destroyed, and the conversion's intermediate buffer is released without waiting on the returned value's lifetime
