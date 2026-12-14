# Metadata and links

## Information

| Function | What it does |
|---|---|
| `stat(path)` | `FileInfo`, following links |
| `lstat(path)` | `FileInfo` of the link itself |
| `exists(path)`, `is_file(path)`, `is_dir(path)`, `is_symlink(path)` | never raise; a dangling link does not `exists` |
| `file_size(path)` | size in bytes |
| `free_space(path)` | bytes available to the caller on that volume |
| `is_dir_symlink(path)` | a link that points at a directory |

`FileInfo` has `path`, `name`, `kind` (`FILE_REGULAR`, `FILE_DIR`, `FILE_SYMLINK`, `FILE_OTHER`), `size`, `mode`, `mtime_sec`, `mtime_nsec`, `link_target_is_dir`, `nlink`, `inode`, and the methods `is_file()`, `is_dir()`, `is_symlink()`, `is_readonly()`, `mtime_millis()`.

## Permissions and times

| Function | What it does |
|---|---|
| `set_mode(path, mode)` | set permission bits (see [Platforms](platforms.md)) |
| `set_modified(path, sec, nsec=0)` | set the modification time, since 1970-01-01 UTC |

```tigr
import tigrfs_windows as fs

def main() -> int:
    f: str = fs.make_temp_file()
    fs.write_text(f, "x")
    fs.set_modified(f, 1000000000, 123000000)
    info = fs.stat(f)
    print(info.size, info.mtime_millis())    # 1 1000000000123
    fs.set_mode(f, 292)                      # 0o444
    print(fs.stat(f).is_readonly())          # True
    fs.set_mode(f, 420)                      # 0o644
    fs.remove_file(f)
    return 0

main()
```

## Links

| Function | What it does |
|---|---|
| `make_symlink(target, link_path)` | create a symbolic link |
| `read_link(path)` | the target text of a link |
| `real_path(path)` | absolute path with every link resolved; the file must exist |
| `hard_link(existing, new_path)` | create a hard link |

Windows needs a privilege or Developer Mode to create symbolic links.

```tigr
import tigrfs_windows as fs
from tigrfs.types import FsError

def main() -> int:
    work: str = fs.make_temp_dir("", "demo-")
    target: str = fs.path_join(work, "data.txt")
    fs.write_text(target, "hello")
    hard: str = fs.path_join(work, "hard.txt")
    fs.hard_link(target, hard)
    print(fs.stat(hard).nlink)               # 2
    link: str = fs.path_join(work, "soft.txt")
    try:
        fs.make_symlink("data.txt", link)
        print(fs.read_link(link), fs.read_text(link))
    except FsError as e:
        print("no symlink here:", e)
    fs.remove_all(work)
    return 0

main()
```

## Current directory and process helpers

| Function | What it does |
|---|---|
| `current_dir()`, `set_current_dir(path)` | read and change the working directory |
| `absolute(path)` | absolute, cleaned form; the file need not exist |
| `monotonic_millis()` | a monotonic clock; only differences mean something |
| `path_join(a, b)`, `path_clean(p)`, `path_base(p)`, `path_dir(p)`, `path_ext(p)` | the [Go path rules](paths.md) with the flavour of the adapter |

Each adapter also has the constants `IS_WINDOWS` and `SEP`.
