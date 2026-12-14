# Architecture

## Two adapters, one pure core

In compiler 0.2.4 a Linux ELF that contains any `kernel32` extern traps at start, a Windows exe that contains a `libc.so.6` extern does not load, and there is no conditional import. One source file cannot serve both systems. The adapters therefore expose the same function names and the program picks one import line, like `tigr-serial`. Everything that is not an OS call (path rules, error kinds and their mapping, `FileInfo`, the walk order, temporary names) is in the pure core and tested once against Go and Rust on both targets.

```mermaid
graph TD
    W[tigrfs_windows] --> C[tigrfs: types, walk, path, rustpath]
    L[tigrfs_linux] --> C
    P[tigr_fs] --> C
    W --> T[tigr-win32]
    W --> K[kernel32]
    L --> G[libc]
```

## Sans-IO walk

`tigrfs.walk.Walker` decides order and depth; the adapter lists a directory only when asked. The same code gives the options of `walkdir` (`max_depth`, `contents_first`, `follow_links` with each real directory visited once, so link loops end) and the post-order that `remove_all` needs.

## Windows adapter

Built on `tigr-win32` (installed, not copied) for file I/O, `FindFirstFileW` listing, text conversion and error messages. The adapter adds what the thin binding lacks: stat by handle (size, mtime, link count, file id, reparse tag), exclusive create, junctions and symlinks, `readlink` through `FSCTL_GET_REPARSE_POINT`, `realpath`, `set_modified`, the long path prefix, and read-only handling in delete and chmod. Extern declarations shared with `tigr-win32` are imported, not redeclared, so a program can use both.

## Linux adapter

Thin libc calls: `statx`, `open64`, `pread64`, `pwrite64`, `opendir`, `readdir` (kind from `d_type`), plain `rename`, `realpath`, `utimensat`, `statvfs`. Buffers are `calloc` blocks because the Linux build of compiler 0.2.4 has no `mem.alloc`.

## Design choices

- `mode` is Unix permission bits on both systems; the Windows mapping follows Go's `os.Chmod`.
- Atomic write is a temporary file in the same directory (exclusive create, retry on collision), write, flush (`FlushFileBuffers` or `fsync`), atomic replace (`MoveFileExW` with `REPLACE_EXISTING|WRITE_THROUGH`, or `rename`), then `fsync` of the directory on Linux.
- The API shape follows Rust `std::fs` (`create_dir_all`, `read_dir`, `remove_dir_all` as `remove_all`); errors follow Go (a portable kind, like `errors.Is(err, fs.ErrNotExist)`). Names that equal a libc symbol (`mkdir`, `rename`, `chmod`, `symlink`, `readlink`, `realpath`) are avoided because a Tigr extern is named after its C symbol.

## Origin and licences

Go `path/filepath` and `internal/filepathlite` (Go 1.27.4, BSD-3-Clause, https://go.dev) and Rust `std::path` (Rust 1.100.1, MIT OR Apache-2.0, https://github.com/rust-lang/rust) are ported in `tigrfs/path.tg` and `tigrfs/rustpath.tg`; the notices are in [LICENSE-UPSTREAM](../LICENSE-UPSTREAM). The rest is implemented from the Win32 and POSIX documentation. Ideas only, no code: the Rust crates `tempfile` (MIT OR Apache-2.0), `walkdir` (MIT OR Unlicense) and `fs_extra` (MIT). The module is dual licensed [MIT](../LICENSE-MIT) or [Apache-2.0](../LICENSE-APACHE).
