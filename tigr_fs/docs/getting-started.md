# Getting started

## Install

```
daomai install tigr-fs-0.1.1
daomai install tigr-win32-0.1.0     # only for programs built for Windows
```

DaoMai 0.2.4 does not install dependencies. The Linux adapter needs no other module.

## Pick an import

| Need | Import |
|---|---|
| Files and directories, Windows build | `tigrfs_windows` |
| Files and directories, Linux build | `tigrfs_linux` |
| Only path text and shared types, any target | `tigrfs.path`, `tigrfs.rustpath`, `tigrfs.types`, `tigrfs.walk`, or all of them as `tigr_fs` |

The two adapters have the same function names, so a program usually differs in one line. There is no conditional import in compiler 0.2.4: see [Architecture](architecture.md).

`tigr_fs` is new: it is not part of release v0.1.1 and is not yet listed as an import in `update.json`. It comes with the next release.

## Build

The adapters call the operating system, so build a native program. `daomai run` cannot call `kernel32`.

```
daomai build app.tg -o app.exe
daomai build app.tg -o app --target linux-x64
```

The path code is pure and also works under `daomai run`.

## First program

```tigr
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

For Linux, replace the first line with `import tigrfs_linux as fs`.

## The portable package

```tigr
from tigr_fs import join, file_name, extension

def main() -> None:
    p: str = join("/srv/data", "logs/app.tar.gz", False)
    print(p)                       # /srv/data/logs/app.tar.gz
    print(file_name(p, False))     # app.tar.gz
    print(extension(p, False))     # gz

main()
```
