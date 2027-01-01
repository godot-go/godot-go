## MODIFIED Requirements

### Requirement: Container Argument Decoding Does Not Retain References
Container values received as arguments from Godot are valid only for the duration of the call; retaining one beyond the call requires an explicit copy. The Go side SHALL NOT hold a refcount that outlives the call: a ptrcall container argument is decoded as a borrow (no Go-side refcount), and a varcall container argument is decoded as an owned copy that is released after the call.

#### Scenario: Ptrcall decode of a container argument
- **WHEN** a Godot ptrcall passes a container argument (`Array` or a `Packed*Array`) to a Go method
- **THEN** the container is decoded by byte-copy without invoking a GDExtension copy constructor, leaving the Godot-side refcount unchanged

#### Scenario: Ptrcall decode of PackedVector4Array
- **WHEN** a Godot ptrcall passes a `PackedVector4Array` argument to a Go method
- **THEN** the argument is decoded by raw byte-copy without invoking the copy constructor, and consuming it retains no reference on the Godot-side buffer

#### Scenario: Varcall decode of a container argument
- **WHEN** a Godot varcall passes a container argument (`Array`, `Dictionary`, or a `Packed*Array`) to a Go method
- **THEN** the container is produced via the type-from-variant constructor as an owned copy that stays alive for the duration of the call (correct whether the supplied Variant is the same container type or a convertible one, e.g. `Array[int]` → `PackedInt64Array`), and the copy is released only after the return value has been encoded, so no reference is retained by the Go side after the call

### Requirement: Container Round-Trips Are Correct And Leak-Free
Container arguments and return values SHALL round-trip with correct contents in both call styles; consuming a container argument SHALL NOT leave a Go-side reference retained after the call, and returning a freshly built container through either call style SHALL release the Go-side source reference after the output owns its own reference.

#### Scenario: Echo round-trip preserves contents
- **WHEN** a GDScript caller passes a container to an echo method via ptrcall and via varcall
- **THEN** the returned container equals the input container's contents

#### Scenario: Arg-consume method leaves no retained reference
- **WHEN** a GDScript caller passes a container to a method that reads but does not return it, via ptrcall and via varcall
- **THEN** the method observes the correct contents and no container reference is retained by the Go side after the call

#### Scenario: Ptrcall consume of PackedVector4Array leaves nothing retained
- **WHEN** a GDScript caller passes a `PackedVector4Array` to a reflective ptrcall method that reads it without returning it
- **THEN** the Go side retains no reference to the argument's buffer after the call, so the caller's buffer is freed when the caller drops it

#### Scenario: Varcall fresh container return releases the Go-side source
- **WHEN** a Go method builds a new `Array`, `Dictionary`, or `Packed*Array` and returns it through the varcall path
- **THEN** the output Variant holds its own reference and the Go-side source reference is destroyed after encoding, so the container is freed when the GDScript result is dropped
