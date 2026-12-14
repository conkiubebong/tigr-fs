# Module map

Public API and dependency map for **tigr-fs**.

## Capabilities

Install with `daomai install tigr-fs`. Imports: `tigrfs` (shared pure code), `tigr_fs` (the same code in one import, from the next release), `tigrfs_windows`, `tigrfs_linux` (pick one per build target). Windows x64 and Linux x64 verified. See [docs/](docs/README.md) for user documentation and [the root README](../README.md) for the import table. Tests are in `tests/` (`tests/run_tests.ps1`).

## Source ownership

| File | Owns |
| --- | --- |
| `tigr_fs/__init__.tg` | main package, re-exports `tigrfs.types`, `walk`, `path`, `rustpath` |
| `tigrfs/__init__.tg` | package entry, re-exports `tigrfs.types` |
| `tigrfs/path.tg` | Go `path/filepath` rules for both flavours |
| `tigrfs/rustpath.tg` | Rust `std::path` rules for both flavours |
| `tigrfs/types.tg` | `FsError`, `FileInfo`, `DirEntry`, `WalkEntry`, kinds, errno and Win32 error mapping, temp names, `utf8_bytes` |
| `tigrfs/walk.tg` | `Walker` (sans-IO order of a directory walk) |
| `tigrfs_windows.tg` | kernel32 calls: `GetFileInformationByHandle(Ex)`, `SetFileAttributesW`, `SetEndOfFile`, `SetFileTime`, `CreateSymbolicLinkW`, `CreateHardLinkW`, `DeviceIoControl`, `GetFinalPathNameByHandleW`, `GetCurrentDirectoryW`, `SetCurrentDirectoryW`, `GetFileAttributesExW`, `GetDiskFreeSpaceExW`; the rest is imported from `win32.file` |
| `tigrfs_linux.tg` | libc calls: `statx`, `open64`, `__read`, `__write`, `pread64`, `pwrite64`, `ftruncate64`, `fsync`, `fchmod`, `chmod`, `mkdir`, `rmdir`, `unlink`, `rename`, `symlink`, `link`, `readlink`, `realpath`, `opendir`, `readdir`, `closedir`, `getcwd`, `chdir`, `getenv`, `getpid`, `clock_gettime`, `utimensat`, `statvfs`, `strerror`, `__errno_location`, `calloc`, `free` |

## Public API

- `tigrfs.path` - `clean(p, w)`, `join(a, b, w)`, `join_list(elems, w)`, `split_dir`, `split_file`, `base`, `dir`, `ext`, `is_abs`, `volume_name`, `volume_len`, `rel`, `split_list`, `to_slash`, `from_slash`, `match(pattern, name, w)`, `is_local`, `is_reserved_name`, `sep`, `is_sep`, `same_word`
- `tigrfs.rustpath` - `components`, `file_name`, `has_file_name`, `file_stem`, `extension`, `has_extension`, `parent`, `has_parent`, `with_extension`, `with_file_name`, `push`, `starts_with`, `ends_with`, `strip_prefix`, `is_absolute`, `has_root`, `prefix_len`
- `tigrfs.types` - `FsError`, `FileInfo`, `DirEntry`, `WalkEntry`, `KIND_*`, `FILE_*`, `kind_of_errno`, `kind_of_win32`, `sort_entries`, `temp_name`, `utf8_bytes`
- `tigr_fs` - everything listed above for `tigrfs.*`, plus `Components`, `COMP_*`, `PREFIX_*`, `prefix_kind`
- `tigrfs.walk` - `Walker(root, root_kind, max_depth, contents_first, sep)`
- `tigrfs_windows` and `tigrfs_linux` (same names) - `stat`, `lstat`, `exists`, `is_file`, `is_dir`, `is_symlink`, `file_size`, `free_space`, `create_dir`, `create_dir_all`, `read_dir`, `walk`, `remove`, `remove_file`, `remove_dir`, `remove_all`, `rename_path`, `move_path`, `read_file`, `read_range`, `read_text`, `write_file`, `write_text`, `append_file`, `write_range`, `truncate`, `write_atomic`, `temp_dir`, `make_temp_file`, `make_temp_dir`, `set_mode`, `make_symlink`, `read_link`, `real_path`, `hard_link`, `set_modified`, `copy_file`, `copy_dir`, `dir_size`, `current_dir`, `set_current_dir`, `absolute`, `monotonic_millis`, `path_join`, `path_clean`, `path_base`, `path_dir`, `path_ext`, `IS_WINDOWS`, `SEP`, `is_dir_symlink`; Linux also `create_dir_mode`

## Dependencies

- `tigrfs_windows` -> `tigr-win32` v0.1.0 (`win32.file`, `win32.text`, `win32.errors`, `win32.path`, `win32.process`, `win32.clock`). Declared in update.json.
- `tigrfs_linux` -> none.
- `tigrfs.*` -> none.
- `tigr_fs` -> `tigrfs.*` only.