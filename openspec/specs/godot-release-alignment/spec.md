# godot-release-alignment Specification

## Purpose

Keeps the binding's bundled GDExtension headers, generated API surface, user documentation, demo compatibility setting, and CI toolchain aligned to one declared Godot stable release.

## Requirements

### Requirement: Bundled GDExtension headers come from the declared release

The repository SHALL bundle `godot_headers/extension_api.json` and `godot_headers/godot/gdextension_interface.h` as dumped by a Godot binary of the release declared in project documentation, so the API metadata and C interface header describe the same engine build.

#### Scenario: Headers identify the declared release
- **WHEN** the bundled `extension_api.json` header is inspected
- **THEN** its version fields and full name identify the declared stable release and the bundled interface header was dumped from that same binary.

#### Scenario: Header refresh uses the declared binary
- **WHEN** `GODOT=/path/to/godot make update_godot_headers_from_binary` is run with a binary of the declared release
- **THEN** both bundled header files match the output of that binary.

### Requirement: Generated bindings track the bundled headers

All checked-in generated binding artifacts SHALL be reproducible by running `make generate` against the bundled headers, so new classes, methods, enums, singletons, native-structure fields, and interface signature changes appear in the Go bindings and removed engine API entries disappear.

#### Scenario: Regeneration matches checked-in output
- **WHEN** `make generate` is run against unchanged bundled headers
- **THEN** the generated files remain unchanged.

#### Scenario: Regenerated bindings compile
- **WHEN** the bundled headers are refreshed to Godot 4.8-stable and the bindings are regenerated
- **THEN** `make build` succeeds with the new API surface and the updated `object_set_script_instance` wrapper signature.

### Requirement: Docs, demo, and CI target the declared release

README version statements, the demo's `compatibility_minimum` and project features, and all GHA workflow Godot download URLs (including `ci_build_godot_*`) SHALL reference the same Godot 4.8-stable release as the bundled headers.

#### Scenario: Version references agree
- **WHEN** documentation, demo configuration, and all GitHub Actions workflow YAML files are searched for Godot version references
- **THEN** they consistently name Godot 4.8 / 4.8-stable with no stale 4.7 references.
