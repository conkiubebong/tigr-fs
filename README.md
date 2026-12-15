# tigr_fs

Portable file system for Tigr programs on Windows and Linux: stat, directories, walk, whole-file and range I/O, atomic write, temporary files and directories, permissions, symlinks, copy and move, plus the path rules of Go `path/filepath` and Rust `std::path`. Verified targets: Windows x64 and Linux x64.

## Install

```
daomai install tigr-fs-0.1.1
daomai install tigr-win32-0.1.0     # only for programs built for Windows
```

DaoMai 0.2.4 does not install dependencies, hence the second line.

## Quick start

```tigr
# build: daomai build app.tg -o app.exe   (Linux: import tigrfs_linux, --target linux-x64)
import tigrfs_windows as fs

def main() -> int:
    work: str = fs.make_temp_dir("", "demo-")
    cfg: str = fs.path_join(work, "app.json")
    fs.write_atomic(cfg, fs.utf8_bytes("{}"))
    print(fs.read_text(cfg))
    fs.remove_all(work)
    return 0

main()
```

Data is a `list[int]` of byte values (0 to 255). Failing calls raise `FsError`.

## Imports

| Import | Gives | Page |
|---|---|---|
| `tigrfs_windows` | the file system on Windows (needs `tigr_win32`) | [Files](tigr_fs/docs/files.md), [Directories](tigr_fs/docs/directories.md), [Metadata and links](tigr_fs/docs/metadata-and-links.md) |
| `tigrfs_linux` | the same functions on Linux (no other module) | [Platforms](tigr_fs/docs/platforms.md) |
| `tigrfs.path` | Go `filepath` rules for Windows or Unix paths | [Paths](tigr_fs/docs/paths.md) |
| `tigrfs.rustpath` | Rust `std::path` rules for Windows or Unix paths | [Paths](tigr_fs/docs/paths.md) |
| `tigrfs.types`, `tigrfs.walk` | shared types and the sans-IO walker | [Errors](tigr_fs/docs/errors.md), [Directories](tigr_fs/docs/directories.md) |
| `tigr_fs` | all the portable code above in one import (not in v0.1.1; comes with the next release) | [Getting started](tigr_fs/docs/getting-started.md) |

Full index: [tigr_fs/docs/README.md](tigr_fs/docs/README.md). Licence: MIT or Apache-2.0; notices for ported code in [LICENSE-UPSTREAM](tigr_fs/LICENSE-UPSTREAM).
