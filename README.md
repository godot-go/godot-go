[![godot-go CI on Linux](https://github.com/godot-go/godot-go/actions/workflows/ci_linux.yaml/badge.svg?branch=main)](https://github.com/godot-go/godot-go/actions/workflows/ci_linux.yaml)
[![godot-go CI on Windows](https://github.com/godot-go/godot-go/actions/workflows/ci_windows.yaml/badge.svg?branch=main)](https://github.com/godot-go/godot-go/actions/workflows/ci_windows.yaml)
[![godot-go CI on macOS](https://github.com/godot-go/godot-go/actions/workflows/ci_macos.yaml/badge.svg?branch=main)](https://github.com/godot-go/godot-go/actions/workflows/ci_macos.yaml)

---

# godot-go: Go bindings for Godot 4.8

[Go](https://golang.org/) bindings for the [Godot Game Engine](https://github.com/godotengine/godot) cross-platform game engine. godot-go integrates into Godot through the Godot GDExtension API through cgo.

The project is currently under heavy development. The API should be considered __EXPERIMENTAL__ and is subject to change. The API is expected to become more stable as we get closer to a 1.0 release.

## Current State of the Project

Here are some high level bullet points:
* You must have a minimum of Godot 4.8.
* The tests confirm basic functionality.
* Object, StringName, and built-in refcount lifetimes are covered by the test leak gates and regression probes. One documented bounded leak remains: returning an unmutated defensive clone as a borrow echo retains one reference per call (see `openspec/specs/borrow-echo-detection/spec.md`).
* Not all variant types have been tested.
* Go to [godot-go-demo-projects](https://github.com/godot-go/godot-go-demo-projects) to look at demo projects running a mix of godot-go and GDScript classes.

## Supported Platforms

CI builds and runs the full test suite on:

| Platform | Architectures |
|----------|---------------|
| Linux    | amd64         |
| Windows  | amd64         |
| macOS    | arm64, amd64  |

Other `GOOS`/`GOARCH` combinations may build with `-buildmode=c-shared`
(see [Build the shared library](#4-build-the-shared-library)), but are not
gated by CI.

Web exports (WASM) are not supported: GDExtension web loading requires an
Emscripten-built wasm module, and Go's `c-shared` buildmode cannot target
`js/wasm` (no cgo, no dynamic library loading in the browser).

## Getting Started

Requirements:
* clang-format
* gcc
* go 1.27.x
* goimport

### Building Godot-Go

In order for godot-go to work correctly, you must make sure the godot_headers are in sync between your godot binary and godot-go. Development is built and tested off of [Godot 4.8](https://github.com/godotengine/godot-builds/releases/tag/4.8-stable).

    # Install go dependencies
    make installdeps

    # exports the latest gdextension_interface.h and extension_api.json from the godot binary
    GODOT=/some_path/bin/godot make update_godot_headers_from_binary

    # generates code for wrapping gdextension_interface.h and extension_api.json
    make generate

    # build godot-go
    make build

#### Alpine / musl libc

On musl-based systems such as Alpine Linux, godot-go builds as-is with the optional
C-side backtrace printing compiled out (musl provides no `execinfo` interface). Alpine's
package repositories ship no installable execinfo implementation, so capture stays
compiled out there unless you supply one: build or obtain a library providing the
glibc-compatible `execinfo` interface (`execinfo.h` plus the `backtrace` /
`backtrace_symbols` symbols) and point the build at it:

    make build EXTRA_CGO_CFLAGS='-DGODOT_GO_ENABLE_EXECINFO -I/path/to/execinfo/include' EXTRA_CGO_LDFLAGS='-L/path/to/execinfo/lib -lexecinfo'

On glibc and Apple systems nothing extra is needed; the backtrace path is selected
automatically. On Windows, capture is compiled in by default and uses the same
PE/COFF libbacktrace copy that Godot bundles for MinGW builds. It reads the DWARF
embedded in the extension DLL, so no PDB or CodeView link step is needed and the
DLL does not import `dbghelp.dll`. Frames in the DLL print
`function (file:line) (ip 0x…)`; frames in other modules keep the
`module.dll+0xoffset (ip 0x…)` form. The test suite proves capture end-to-end on
every CI platform with a narrow probe window (`stacktrace-probe capture=<0|1>`);
on Windows `capture=0` now means the build is broken. The vendored copy is
BSD-3-Clause; see `pkg/log/libbacktrace/LICENSE` and its `README.md` for
provenance.

Captured frames resolve offline to function plus file:line — feed any printed
`module+0xoffset` to Go's own resolver against the debug-built library:

    echo 0x536e61 | go tool addr2line test/demo/lib/libgodotgo-test-linux-amd64.so

Use `go tool addr2line`, not GNU `addr2line`, which effectively hangs on the
Go DWARF in these debug builds. Inside the probe window the Go side also
prints its own stack (`stacktrace-probe go-stack`), giving live file:line for
Go frames on every platform, including ones where native capture is stubbed
out.

The same works for Windows frames against the DLL from the `windows-test-lib`
CI artifact — that platform wants addresses rebased onto the library's
preferred image base, which `llvm-objdump -p` reports:

    BASE=$(llvm-objdump -p libgodotgo-test-windows-amd64.dll | awk '/ImageBase/{print "0x"$2}')
    echo $((BASE + 0x987ad)) | go tool addr2line libgodotgo-test-windows-amd64.dll

The DLL carries DWARF for both C and Go frames; no PDB is produced or shipped.

### Test

Once the project successfully builds, run the following commands to generate cached files for the test demo project for the first time (don't be concerned if it fails):

    GODOT=/some_path/bin/godot make ci_gen_test_project_files

From here on out, you will just need to run the following command to iteratively test:

    GODOT=/some_path/bin/godot make test

This will run the demo project in the test directory.

The expected output can be found in the CI logs.

### Using godot-go in your own project

This walks through the smallest possible project: one Go class exposed to
GDScript. Full working examples live in
[godot-go-demo-projects](https://github.com/godot-go/godot-go-demo-projects)
and in this repo's own [test/demo](test/demo) project.

Suggested layout:

    mygame/
      project.godot
      main.tscn
      mygame.gdextension
      lib/                # built extension libraries live here
      go.mod
      main.go
      hello/hello.go

#### 1. Add godot-go to your Go module

    go mod init mygame
    go get github.com/godot-go/godot-go@v0.3.75

When developing against a local checkout instead, point the module at it:

    go mod edit -replace github.com/godot-go/godot-go=/path/to/godot-go

#### 2. Write the extension entry point

The library is a Go `package main` built in `c-shared` mode. Its `//export`
function name must match `entry_symbol` in the `.gdextension` file. At least
one initialisation level must be registered or `Init()` refuses to start.

```go
package main

import "C"

import (
    "mygame/hello"
    "unsafe"

    "github.com/godot-go/godot-go/pkg/core"
    "github.com/godot-go/godot-go/pkg/ffi"
    "github.com/godot-go/godot-go/pkg/gdclassimpl"
)

//export MyGameInit
func MyGameInit(p_get_proc_address unsafe.Pointer, p_library unsafe.Pointer, r_initialization unsafe.Pointer) bool {
    initObj := core.NewInitObject(
        (ffi.GDExtensionInterfaceGetProcAddress)(p_get_proc_address),
        (ffi.GDExtensionClassLibraryPtr)(p_library),
        (*ffi.GDExtensionInitialization)(unsafe.Pointer(r_initialization)),
    )

    initObj.RegisterSceneInitializer(func() {
        hello.RegisterClassHello()
    })

    initObj.RegisterSceneTerminator(func() {
        hello.UnregisterClassHello()
        gdclassimpl.DestroyAllCachedClassNames()
    })

    return initObj.Init()
}

func main() {}
```

#### 3. Define a class in Go

A valid extension class must:

* have a Go struct name equal to its reported Godot class name,
* embed its parent class's generated `Impl` type as the **first** field,
* report the parent name without the `Impl` suffix.

```go
package hello

import (
    "github.com/godot-go/godot-go/pkg/builtin"
    "github.com/godot-go/godot-go/pkg/core"
    "github.com/godot-go/godot-go/pkg/gdclassimpl"
)

type Hello struct {
    gdclassimpl.NodeImpl
}

func NewHelloFromOwnerObject(owner *builtin.GodotObject) builtin.GDClass {
    obj := &Hello{}
    obj.SetGodotObjectOwner(owner)
    return obj
}

func (h *Hello) GetClassName() string       { return "Hello" }
func (h *Hello) GetParentClassName() string { return "Node" }

func (h *Hello) SayHello() string { return "hello from Go" }

func RegisterClassHello() {
    core.ClassDBRegisterClass(NewHelloFromOwnerObject, []core.PropertyDescriptor{}, nil, func(t *Hello) {
        core.ClassDBBindMethod(t, "SayHello", "say_hello", nil, nil)
    })
}

func UnregisterClassHello() {
    core.ClassDBUnregisterClass[*Hello]()
}
```

`ClassDBBindMethod` binds the Go method `SayHello` as the GDScript method
`say_hello`. Virtuals, signals, properties, typed method overloads, and
varargs methods are covered in [docs/overview.md](docs/overview.md).

#### 4. Build the shared library

    mkdir -p lib
    CGO_ENABLED=1 go build -buildmode=c-shared \
        -o lib/libmygame-linux-amd64.so .

Go also writes a matching `.h` file next to the output. For other targets set
`GOOS`/`GOARCH` and the matching output name/extension (`*.dll` for Windows,
`*.framework` for macOS) — for example Linux arm64:

    CGO_ENABLED=1 GOOS=linux GOARCH=arm64 go build -buildmode=c-shared \
        -o lib/libmygame-linux-arm64.so .

#### 5. Declare the extension to Godot

Create `mygame.gdextension` describing the entry symbol and where to find the
built library per platform:

    [configuration]

    entry_symbol = "MyGameInit"
    compatibility_minimum = "4.8"

    [libraries]

    linux.debug.x86_64 = "res://lib/libmygame-linux-amd64.so"
    linux.release.x86_64 = "res://lib/libmygame-linux-amd64.so"
    windows.debug.x86_64 = "res://lib/libmygame-windows-amd64.dll"
    windows.release.x86_64 = "res://lib/libmygame-windows-amd64.dll"
    macos.debug.x86_64 = "res://lib/libmygame-macos-amd64.framework"
    macos.release.x86_64 = "res://lib/libmygame-macos-amd64.framework"

Open the project in the Godot editor once (or run
`godot --headless --path . --editor --quit`) so Godot imports the extension;
it records the `.gdextension` in `project.godot` under `[native_extensions]`.
From then on the classes are available in GDScript:

```gdscript
extends Node

func _ready() -> void:
    var hello := Hello.new()
    print(hello.say_hello())
```

Then run the project:

    godot --path .

#### Notes

* Keep `godot_headers/` in sync with the Godot binary you run
  (`make update_godot_headers_from_binary`, then `make generate`); mismatched
  headers and engine versions are the most common cause of mysterious load
  failures.
* On macOS the `c-shared` output is a plain Mach-O dylib, but naming it
  `*.framework` matches the examples here: Godot falls back to `dlopen` when
  the path is not a framework bundle, so the name works.
* On Windows the extension library stays pinned in the process and cannot be
  hot-reloaded — restart the process after rebuilding.
* On musl systems (e.g. Alpine), see the Alpine / musl section above.
* If Godot reports "Can't open dynamic library", check the library path in
  your `.gdextension` file matches the actual filename and architecture, and
  that the module was built with `-buildmode=c-shared`.

## Documentation

A living doc of godot-go is maintained at [docs/overview.md](docs/overview.md).

## Contact

I'm happy to help out anyone interested in the project. Please leave a message in the [Discussion boards](https://github.com/godot-go/godot-go/discussions) or you can add me (surgical#3758) as a friend on the [Godot Engine Discord](https://discord.gg/qZHMsDg) servers. I primarily frequent the **gdnative-dev** room.

## References

* Go 101 article on [Type-Unsafe Pointers](https://go101.org/article/unsafe.html)
* Cheatsheet for [cgo data type conversion](https://gist.github.com/zchee/b9c99695463d8902cd33)
* Cross compilation with cgo with [xgo](https://github.com/karalabe/xgo)
* vscode-go patch to [support cgo](https://github.com/golang/go/issues/35721#issuecomment-568543991)
* Check [unsafe pointer conversion](https://blog.gopheracademy.com/advent-2019/safe-use-of-unsafe-pointer/)
* Loading nativescript libraries with a godot server build requires manual modification to the library [.tres](https://godotengine.org/qa/63890/how-to-open-gdnative-projects-with-headless-server-godot).
* Working with [GDB Go extension](https://nanxiao.me/en/the-tips-of-using-gdb-to-debug-golang-program/)

## Credit

* Inspiration for the project was taken from ShadowApex's earlier project: [godot-go](https://github.com/ShadowApex/godot-go)
* Inspiration also from [godot-cpp](https://github.com/godotengine/godot-cpp/)
