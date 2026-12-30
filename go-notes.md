# Go Notes

## Why Go (vs. C & Rust)

- **Over C:** Keeps C's systems mental model without manual `malloc`/`free` or header/Makefile boilerplate; bridges cleanly to Swift later.
- **Over Rust (filesystem & Unix CLI tools):** Disk I/O and syscalls are the bottleneck (not GC), and Go's stdlib + plain `string` paths + goroutines skip Rust's `PathBuf`/lifetime/async ceremony.

## PATH & VS Code (macOS)

- Interactive terminals read `~/.zshrc`; non-interactive shells read `~/.zshenv`.
- Reloading VS Code doesn't refresh GUI `PATH`—open a new terminal (`source ~/.zshrc`), or `Cmd+Q` + reopen VS Code for extensions.

## Modules, Compiling & Running

- **Go module:** A directory tree of Go packages with a `go.mod` at its root defining its import path and dependencies.
- `go mod init <path>` — initializes and writes a new `go.mod` file that creates a module.
- `go mod tidy` — syncs `go.mod` / `go.sum` to match the module's source code.
- `go mod edit` — reconfigures `go.mod` (`-module`, `-replace old=new`, `-go=ver`).
- **SemVer (`vMAJOR.MINOR.PATCH`):** Breaking / compatible feature / bug fix (`v0.0.0-...` = untagged/local pseudo-version).
- `go build -o count .` — compiles the current `package main` into a native binary.
- `go run .` — compiles and runs the whole current-directory package temporarily (no binary left behind; prefer over `go run main.go`).

## Syntax & `fmt`

- **Multiple returns:** Functions/methods can return multiple values (e.g., `(T, error)`); every `return` must supply all of them.
- **`nil` vs. non-nil:** `nil` = zero value for pointers, interfaces (`error`), slices, maps, channels, functions; non-nil = a real value is present (`err != nil`).
- **`:=`:** Short variable declaration inside functions—declares, initializes, and infers type (`x := "hi"`).
- **Factored `import (...)`:** Group packages in `(...)` at the top after `package`; cannot be nested.
- **Delimiters:** `()` groups declarations (`import (...)`); `{}` = blocks, structs, literals; `[]` = arrays, slices, indexing, generics.
- **Slices (`[]T`):** Omit the size inside `[]` (e.g., `[]string{"a", "b"}`) to declare a dynamically resizable slice backed by an underlying array (unlike fixed `[N]T` arrays).
- **`fmt`:** Go's `<stdio.h>` (`Println`, `Printf`, `Sprintf` → `string`, `Fprintf`, `Errorf`; `%v` formats any value).

## Gotchas

- **Empty/broken `.go` file (`EOF` error):** `go build` parses every `.go` file in the directory—an empty file (no `package` line) fails with `expected 'package', found 'EOF'`.
- **Unused imports auto-removed:** Go makes unused imports a compile error, so VS Code (`gopls`/`goimports`) strips unreferenced imports on save (and auto-adds them once you use the package and save).
