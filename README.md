# tigr-fs

Portable file system operations for Tigr: stat, read_dir, walk, read, write, atomic write, copy, move, temp files, symlinks, and path helpers. Windows and Linux.

## Install

```
daomai install tigr-fs
```

## Quick start

```tigr
import tigrfs_windows as fs   # Windows
# import tigrfs_linux as fs   # Linux

# Walk a directory tree
entries: list[fs.WalkEntry] = fs.walk("src")
for e in entries:
    print(e.path)

# Read and write files
data: list[int] = fs.read_file("hello.txt")
fs.write_file("copy.txt", data)

# Atomic write (safe even if the process crashes mid-write)
fs.write_atomic("config.json", data)

# Stat a path
info: fs.FileInfo = fs.stat("config.json")
print(str(info.size))
```

## API

### File information

- `stat(path: str) -> FileInfo` — Stat a path, following symlinks. Raises `FsError`.
- `lstat(path: str) -> FileInfo` — Like `stat` but reports a symlink as itself.
- `exists(path: str) -> bool` — `True` when `stat` succeeds.
- `is_file(path: str) -> bool` — `True` for a regular file.
- `is_dir(path: str) -> bool` — `True` for a directory.
- `is_symlink(path: str) -> bool` — `True` when the path itself is a symlink.
- `file_size(path: str) -> int` — Size in bytes.

### Directories

- `read_dir(path: str) -> list[DirEntry]` — Sorted directory listing (no `.` / `..`).
- `walk(root: str, max_depth: int = -1, follow_links: bool = False, contents_first: bool = False) -> list[WalkEntry]` — Recursive tree walk.
- `create_dir(path: str) -> None` — Create one directory.
- `create_dir_all(path: str) -> None` — Create a directory and its missing parents.

### Reading files

- `read_file(path: str) -> list[int]` — Whole file as byte values.
- `read_text(path: str) -> str` — Whole file decoded as UTF-8.
- `read_range(path: str, offset: int, count: int) -> list[int]` — Partial read.

### Writing files

- `write_file(path: str, data: list[int], mode: int = 438) -> None` — Create or truncate.
- `write_text(path: str, text: str) -> None` — Write UTF-8 text.
- `append_file(path: str, data: list[int]) -> None` — Append bytes.
- `write_atomic(path: str, data: list[int], mode: int = 438) -> None` — Write via temp file + rename (crash-safe).

### Remove and rename

- `remove_file(path: str) -> None` — Delete a file.
- `remove_dir(path: str) -> None` — Remove an empty directory.
- `remove_all(path: str) -> None` — Recursively remove a file or directory tree.
- `rename_path(source: str, target: str) -> None` — Rename or move within a volume.
- `copy_file(source: str, target: str) -> None` — Copy a file.
- `move_path(source: str, target: str) -> None` — Move across volumes.

### Temp files

- `make_temp_file(dir_path: str = "", prefix: str = "tmp", suffix: str = "") -> str` — Create a unique temp file; returns its path.
- `make_temp_dir(dir_path: str = "", prefix: str = "tmp") -> str` — Create a unique temp directory.
- `temp_dir() -> str` — System temp directory.

### Path helpers

- `path_join(a: str, b: str) -> str`
- `path_base(p: str) -> str`
- `path_dir(p: str) -> str`
- `path_ext(p: str) -> str`
- `path_clean(p: str) -> str`
- `absolute(path: str) -> str`
- `current_dir() -> str`
- `set_current_dir(path: str) -> None`

### Types

#### `FileInfo`
Result of `stat` / `lstat`. Fields: `path`, `name`, `kind`, `size`, `mode`, `mtime_sec`, `mtime_nsec`. Methods: `is_file()`, `is_dir()`, `is_symlink()`, `is_readonly()`, `mtime_millis()`.

#### `DirEntry`
One entry from `read_dir`. Fields: `name`, `kind`. Method: `is_dir()`.

#### `WalkEntry`
One entry from `walk`. Fields: `path`, `name`, `depth`, `kind`, `error`. Method: `is_dir()`.

#### `FsError`
Raised on failure. Fields: `op`, `path`, `code`, `kind`, `text`. Methods: `is_not_found()`, `is_exists()`, `is_permission()`.

## Platform support

| Platform | Status |
|----------|--------|
| Windows x64 | ✅ |
| Linux x64 | ✅ |
| Android ARM64 | ❌ |

## License
MIT or Apache-2.0 — see LICENSE files.
