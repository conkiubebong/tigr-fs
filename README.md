# tigr-fs

Portable file system for Tigr programs on Windows and Linux: stat, directories, walk, whole-file and range I/O, atomic write, temporary files and directories, permissions, symlinks, copy and move, plus the path rules of Go `path/filepath` and Rust `std::path`.

## Capabilities

Install with `daomai install tigr-fs-0.1.1`. DaoMai 0.2.4 does not install dependencies: for programs built for Windows also run `daomai install tigr-win32-0.1.0` (the Linux adapter needs nothing else). Verified targets: Windows x64 and Linux x64 (cross-built, run in WSL Debian).

| Import | Task | Public API |
| --- | --- | --- |
| `tigrfs_windows` | The file system on Windows (kernel32 through `tigr-win32`), native `daomai build` | functions below |
| `tigrfs_linux` | The file system on Linux (thin libc calls of its own, no other module), `daomai build --target linux-x64` | functions below |
| `tigrfs.path` | Go `filepath` for either flavour (`w=True` Windows, `False` Unix) | `clean`, `join`, `join_list`, `split_dir`, `split_file`, `base`, `dir`, `ext`, `is_abs`, `volume_name`, `rel`, `split_list`, `to_slash`, `from_slash`, `match`, `is_local`, `is_reserved_name` |
| `tigrfs.rustpath` | Rust `std::path::Path` for either flavour | `components`, `file_name`, `file_stem`, `extension`, `has_extension`, `parent`, `has_parent`, `with_extension`, `with_file_name`, `push`, `starts_with`, `ends_with`, `strip_prefix`, `is_absolute`, `has_root` |
| `tigrfs.types` | Shared types, no OS calls | `FsError`, `FileInfo`, `DirEntry`, `WalkEntry`, `KIND_*`, `FILE_*`, `kind_of_errno`, `kind_of_win32`, `temp_name` |
| `tigrfs.walk` | Sans-IO directory walker | `Walker` |

Functions of both adapters (same names, same behaviour; failures raise `FsError`):

| Group | Functions |
| --- | --- |
| Information | `stat`, `lstat`, `exists`, `is_file`, `is_dir`, `is_symlink`, `file_size`, `free_space` |
| Directories | `create_dir`, `create_dir_all`, `read_dir` (sorted, with kinds), `walk(root, max_depth, follow_links, contents_first)` |
| Remove and move | `remove` (file or empty directory), `remove_file`, `remove_dir`, `remove_all` (missing is fine, links are never followed), `rename_path`, `move_path` (rename, else copy and delete) |
| Contents | `read_file`, `read_range`, `read_text`, `write_file`, `write_text`, `append_file`, `write_range`, `truncate`, `write_atomic` |
| Temporary | `temp_dir`, `make_temp_file`, `make_temp_dir` (exclusive creation with retry) |
| Permissions and links | `set_mode`, `make_symlink`, `read_link`, `real_path`, `hard_link`, `set_modified` |
| Copy | `copy_file`, `copy_dir`, `dir_size` |
| Process | `current_dir`, `set_current_dir`, `absolute`, `monotonic_millis`, `path_join`, `path_clean`, `path_base`, `path_dir`, `path_ext` |

Data is `list[int]` (byte values 0..255). `FsError` has `op`, `path`, `code` (errno or Win32 error), `kind` (`KIND_NOT_FOUND`, `KIND_EXISTS`, `KIND_PERMISSION`, `KIND_NOT_EMPTY`, ... the same on both systems) and `text`; `str(e)` reads `read C:\x: The system cannot find the file specified. (os error 2)`.

```tigr
# app.tg   build: daomai build app.tg -o app.exe        (Linux: import tigrfs_linux, --target linux-x64)
import tigrfs_windows as fs
from tigrfs.types import FsError, KIND_NOT_FOUND

def main() -> int:
    work: str = fs.make_temp_dir("", "demo-")
    cfg: str = fs.path_join(work, "conf/app.json")
    fs.create_dir_all(fs.path_dir(cfg))
    fs.write_atomic(cfg, fs.utf8_bytes("{}"))   # readers never see a half file
    for e in fs.walk(work):
        print(e.depth, e.path)
    try:
        fs.read_file(fs.path_join(work, "missing"))
    except FsError as e:
        print(e.kind == KIND_NOT_FOUND, e)
    fs.remove_all(work)
    return 0

main()
```

## Design

- **Two adapters, one shared pure core.** In compiler 0.2.4 a Linux ELF that contains any `kernel32` extern traps at start and a Windows exe that contains a `libc.so.6` extern does not load, and there is no conditional import, so one source cannot serve both systems. The adapters therefore expose the same function names and the program picks one import line, like `tigr-serial`. Everything that is not an OS call (path rules, error kinds and mapping, `FileInfo`, the walker's order, temp names) is in the pure core and tested once against Go and Rust on both targets.
- **Sans-IO walk.** `tigrfs.walk.Walker` decides the order and depth; the adapter only lists a directory when asked. The same code gives walkdir's options (`max_depth`, `contents_first`, `follow_links` with each real directory visited once, so link loops end) and the post-order that `remove_all` needs. Unreadable directories become an entry with `error` set and the walk goes on.
- **Windows built on `tigr-win32`** (installed with `daomai install`, not copied): its file I/O, `FindFirstFileW` listing, text conversion and error messages. The adapter adds what the thin binding lacks: stat by handle (size, mtime, link count, file id, reparse tag), exclusive create, junctions and symlinks, `readlink` through `FSCTL_GET_REPARSE_POINT`, `realpath`, `set_modified`, long path prefix, read-only attribute handling in delete and chmod. The extern declarations it shares with `tigr-win32` are imported, not redeclared, so a program can use both.
- **Linux through libc**: `statx` (glibc 2.28+), `open64`, `pread64`/`pwrite64`, `opendir`/`readdir` (kind from `d_type`), `renameat`-free plain `rename`, `realpath`, `utimensat`, `statvfs`. Buffers are `calloc` blocks (the Linux build has no `mem.alloc`).
- **`mode` is Unix permission bits on both systems.** Windows reports 0o666/0o444 (files) and 0o777/0o555 (directories) from the read-only attribute, and `set_mode` toggles that attribute from the owner write bit, like Go's `os.Chmod`.
- **Atomic write** = temporary file in the same directory (exclusive create, retry on collision), write, flush (`FlushFileBuffers` / `fsync`), atomic replace (`MoveFileExW` with `REPLACE_EXISTING|WRITE_THROUGH` / `rename`), then `fsync` of the directory on Linux. On failure the temporary file is removed and the target is untouched. An existing file keeps its permission bits on Linux.
- **Not copied from Rust:** `std::fs` is a thin layer over system calls; the shape of the API follows it (`create_dir_all`, `read_dir`, `remove_dir_all`-as-`remove_all`) while errors follow Go (`FsError` with a portable kind, like `errors.Is(err, fs.ErrNotExist)`). Names that equal a libc symbol (`mkdir`, `rename`, `chmod`, `symlink`, `readlink`, `realpath`) are avoided because a Tigr extern is named after its C symbol.

## Test

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File tests\run_tests.ps1 [-Daomai <daomai.exe>] [-NoLinux]
```

Runs on Windows (`daomai run` for the pure tests, a native build of the adapter suite) and, unless `-NoLinux`, cross-builds with `--target linux-x64` and runs in WSL Debian (the repository on the Windows drive, and again on ext4 in `/tmp`). The script installs `tigr-win32` into `modules/` if it is missing.

| Test | Checks | What |
| --- | --- | --- |
| `test_path_go.tg` | 2,304 (Windows flavour 1,152 + Unix 1,152) | `tigrfs.path` against `path/filepath` of Go 1.27.4 (`Clean`, `Join`, `Split`, `Base`, `Dir`, `Ext`, `IsAbs`, `VolumeName`, `IsLocal`, `Rel`, `SplitList`, `Match`, `ToSlash`, `FromSlash`) |
| `test_path_rust.tg` | 2,328 | `tigrfs.rustpath` against Rust 1.100.1 `std::path` (components, `parent`, `file_name`, `file_stem`, `extension`, `with_extension`, `with_file_name`, `push`, `strip_prefix`, `starts_with`, `ends_with`, `is_absolute`) |
| `test_fs.tg` | 301 on Windows, 311 on Linux | Real files and folders: round trips of every byte value, 3 MB and 70 KB files, ranges, append, sparse write, truncate, listing, walk options, errors by kind, rename, copy and move trees, atomic write, 60 temp files, mtime, read-only files, links, Unicode names, 300+ character paths, junctions (Windows), files made by PowerShell read by Tigr and files written by Tigr verified by PowerShell |

The golden files `tests/golden_go_*.txt` and `tests/golden_rust_*.txt` come from `tests/golden_src/go/gen.go` and `tests/golden_src/rust` (Rust std on the Windows host for the Windows flavour; the same program built for `x86_64-unknown-linux-musl` and run in WSL for the Unix flavour).

Results on this machine: Windows 10 x64 (compiler 0.2.4) and Debian under WSL2. Windows symbolic links could not be created here (no privilege, error 1314), so `make_symlink` on Windows is covered only by the code path that reports that error; junctions, `read_link`, `real_path` and `remove_all` on a junction are tested for real. macOS and Android were not run.

## Performance

`tests/bench_fs.tg`, release builds, 8 MiB file, 4 KiB atomic writes, 500 small files.

| | Windows (NTFS) | Linux ext4 (WSL) |
| --- | --- | --- |
| `write_file` | 258 MiB/s | 421 MiB/s |
| `read_file` (into `list[int]`) | 85 MiB/s | 106 MiB/s |
| `write_atomic` 4 KiB | 457 files/s | 214 files/s (with `fsync`) |
| create small files | 592 files/s | 10,204 files/s |
| `remove_all` | 4,563 entries/s | 50,200 entries/s |

`read_file` is limited by building a `list[int]`, not by the disk.

## Origin

Go `path/filepath` and `internal/filepathlite` (Go 1.27.4, BSD-3-Clause, https://go.dev) and Rust `std::path` (Rust 1.100.1, MIT OR Apache-2.0, https://github.com/rust-lang/rust) are ported in `tigrfs/path.tg` and `tigrfs/rustpath.tg`; the notices are in `LICENSE-UPSTREAM`. The rest is implemented from the Win32 and POSIX documentation. Ideas only, no code: Rust crates `tempfile` (MIT OR Apache-2.0), `walkdir` (MIT OR Unlicense) and `fs_extra` (MIT). This module is dual licensed MIT or Apache-2.0 (`LICENSE-MIT`, `LICENSE-APACHE`).

Known differences: Windows case-insensitive comparison is ASCII-only here (Go and Rust fold Unicode); `is_reserved_name` also reports `CON.txt` as reserved (older Windows does; Go asks the OS).
