# Week 1 Prospectus: Go Basics for `count` (C → Go)

A quick syntax map from C to Go covering only what you need for **Project 1 (`count`)**, with small examples, expected inputs/outputs, and common pitfalls.

---

## 1. C → Go Syntax Map

| Concept | C | Go |
| --- | --- | --- |
| Entry point | `int main(int argc, char **argv)` | `package main` + `func main()` (use `os.Exit(1)` for non-zero exit) |
| Imports | `#include <stdio.h>` | `import ("fmt"; "os")` |
| Variables | `int n = 0;` | `var n int = 0` or `n := 0` (type inferred, inside functions only) |
| Loops | `for (int i = 0; i < n; i++)` / `while (cond)` | `for i := 0; i < n; i++ {}` / `for cond {}` / `for {}` (infinite) |
| Structs | `typedef struct { int a; } Foo;` | `type Foo struct { a int }` |
| Errors | Return `-1` + check `errno` | Return `(value, error)` and check `if err != nil` |
| Cleanup | `goto cleanup;` / manual `fclose(f)` | `defer f.Close()` (runs when the enclosing function returns) |
| Streams | `FILE *` (`stdin` or `fopen`) | `io.Reader` (`os.Stdin` or `*os.File` from `os.Open`) |
| CLI args | `argv[1] ... argv[argc-1]` | `os.Args[1:]` (`os.Args[0]` is the program name) |

---

## 2. Core Patterns with Inputs & Outputs

### A. Opening a file safely (`os.Open` + `defer`)
```go
f, err := os.Open(path)
if err != nil {
    return err // caller decides whether to log to os.Stderr and exit
}
defer f.Close()
```
- **Input:** `"missing.txt"` → **Output:** `err` is non-nil (`open missing.txt: no such file or directory`).
- **Input:** `"README.md"` → **Output:** `f` is `*os.File` (which implements `io.Reader`), `err` is `nil`.

---

### B. Reading a stream byte-by-byte (`io.Reader` + `bufio.NewReader`)
```go
br := bufio.NewReader(r)
for {
    b, err := br.ReadByte()
    if err == io.EOF {
        break // normal end of stream, NOT an error
    }
    if err != nil {
        return err // real I/O error
    }
    // process byte b
}
```
- **Input:** `"hi\n"` → loop yields `'h'`, `'i'`, `'\n'`, then `io.EOF` and breaks.
- **Input:** `""` (empty file or empty pipe) → first `ReadByte()` returns `io.EOF` immediately and breaks.

---

### C. Formatting output & errors (`fmt.Printf` vs `fmt.Fprintf`)
```go
fmt.Printf("%8d %7d %7d %s\n", lines, words, bytes, name) // stdout
fmt.Fprintf(os.Stderr, "count: %v\n", err)               // stderr
```
- **Why separate `os.Stderr`?** When piping (`./count missing.txt | ...`), error messages on `stderr` won't pollute `stdout` data.

---

### D. Unit testing without temp files (`strings.NewReader`)
In `main_test.go`, `strings.NewReader` implements `io.Reader`, so you can test your counting function directly in memory:
```go
r := strings.NewReader("one two\nthree\n")
// pass r to your count function and assert lines=2, words=3, bytes=14
```

---

## 3. Sample Inputs & Expected `wc` Outputs

Use these to check your understanding of edge cases before and during testing:

| Input | Lines | Words | Bytes | Notes |
| --- | :---: | :---: | :---: | --- |
| `""` (empty) | `0` | `0` | `0` | Immediate `io.EOF` |
| `"hello"` (no trailing `\n`) | `0` | `1` | `5` | `wc` counts `\n` characters for lines, not lines of text |
| `"hello\n"` | `1` | `1` | `6` | Single word ending with newline |
| `"  a   b\t\nc\n"` | `2` | `3` | `10` | Multiple spaces/tabs collapse into word boundaries |
| `"a\nb\n"` + `"c\n"` (2 files) | `3` | `3` | `6` | Prints each file + a `total` line |

---

## 4. Possible Issues & C-to-Go Gotchas

1. **Unused imports or variables won't compile:**
   Unlike C warnings, Go treats unused variables and unused `import`s as **hard compile errors**.
2. **Treating `io.EOF` as a failure:**
   `ReadByte()` (and `Read()`) returns `err == io.EOF` when the stream ends. Always check `if err == io.EOF { break }` *before* `if err != nil { return err }`.
3. **`defer f.Close()` inside a `for` loop:**
   `defer` runs when the **function** returns, not when the loop iteration ends. If you open many files in a loop, put the file-opening + counting in a helper function (e.g. `countFile(path string)`) so `defer f.Close()` runs after each file.
4. **No implicit type conversions:**
   `int` and `byte` (`uint8`) don't mix automatically. Use `b == '\n'` or `b == ' '` (rune/byte literals work with `byte`).
5. **Whitespace detection:**
   For ASCII whitespace (`' '`, `'\n'`, `'\t'`, `'\r'`, `'\v'`, `'\f'`), a small helper or `unicode.IsSpace(rune(b))` handles word boundaries cleanly.
6. **Testing pipes & comparing with `wc`:**
   - `printf "hello world\n" | go run .`
   - `diff <(wc ../README.md) <(go run . ../README.md)`
   *(Note: macOS `wc` pads columns to 8 characters with spaces; `diff -w` ignores whitespace padding differences if your spacing differs slightly.)*
