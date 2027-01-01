## REMOVED Requirements

### Requirement: Non-Echo Source Release Depends On Type And Return Path
**Reason**: The varcall exemption for containers/callables/signals leaked one source reference per call; non-echo source release now applies on both return paths for every copy-return type.
**Migration**: No caller migration needed. The replacement requirement `Non-Echo Source Release Applies To Both Return Paths` keeps the same ownership contract and extends release to varcall.

## ADDED Requirements

### Requirement: Non-Echo Source Release Applies To Both Return Paths
A value classified as owned (not an echo) SHALL be destroyed after encoding on both ptrcall and varcall for every covered type: `StringName`, `NodePath`, `Callable`, `Signal`, `Array`, `Dictionary`, and the nine `Packed*Array` types.

#### Scenario: Distinct value on a releasing path is destroyed after encoding
- **WHEN** a Go method returns a `StringName`, `NodePath`, `Callable`, `Signal`, `Array`, `Dictionary`, or `Packed*Array` whose bytes differ from every argument of the call, through either ptrcall or varcall
- **THEN** the source is classified as owned and destroyed after the output is encoded

#### Scenario: Fresh container returned via varcall releases its source
- **WHEN** a Go method returns a freshly built `Array`, `Dictionary`, or `Packed*Array` through the varcall return path
- **THEN** the output Variant holds its own reference and the return path destroys the Go-side source after encoding

#### Scenario: Variadic return releases unconditionally
- **WHEN** a variadic Go method returns a freshly built refcounted copy-return built-in
- **THEN** no echo classification applies and the return path destroys the Go-side source after encoding

#### Scenario: Echo on varcall defers release to owned-argument cleanup
- **WHEN** a varcall passes a container argument and the Go method returns that argument unchanged
- **THEN** the return encoder classifies it as an echo and does not destroy the source, and the post-call owned-argument cleanup releases the decoded copy exactly once, after the return Variant has been encoded

## MODIFIED Requirements

### Requirement: Same-Content Clones Are Misclassified As Echoes
Content-based classification cannot distinguish an owned copy from the borrow it was cloned from when their bytes are identical — Godot copy constructors share storage (copy-on-write) and StringName interns data. An unmutated defensive clone returned through a path that would release it (both ptrcall and varcall for all covered types) SHALL be treated as a borrow echo, silently retaining exactly one reference per call; this bounded leak is accepted behavior and SHALL NOT crash or corrupt state. Methods that clone an argument and return it unmutated accept this leak; mutating the clone before returning, or returning a freshly built value, avoids it.

#### Scenario: Unmutated defensive clone leaks one reference per call
- **WHEN** a Go method clones a borrowed container or interned-type argument without modifying it and returns the clone through a releasing return path
- **THEN** the clone is classified as a borrow echo and its own reference is retained, one leaked reference per call, with no crash and no double-free

#### Scenario: Mutated clone avoids misclassification
- **WHEN** the clone's bytes differ from the borrow before being returned (because the method mutated it, or built the result independently)
- **THEN** it is classified as owned and destroyed normally after encoding

### Requirement: Detection Spans The Refcounted Built-In Types
The same classification mechanism SHALL apply to `StringName`, `NodePath`, `Callable`, `Signal`, `Array`, `Dictionary`, and the nine `Packed*Array` types wherever a return path performs source release. Dispatch styles whose methods receive raw Variants and never hold borrows (variadic calls) SHALL NOT apply echo suppression.

#### Scenario: Variadic dispatch applies no echo suppression
- **WHEN** a variadic Go method returns a refcounted built-in it constructed from raw Variants
- **THEN** no echo classification applies and the source is released per the type-and-path matrix above

#### Scenario: Varcall container echo is suppressed without double-release
- **WHEN** a Go method returns an `Array` or `Dictionary` argument it received via varcall unchanged
- **THEN** it is classified as a borrow echo so the return encoder does not destroy it, and the post-call owned-argument cleanup releases the decoded copy exactly once
