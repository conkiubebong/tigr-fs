# Files

All functions on this page exist in both `tigrfs_windows` and `tigrfs_linux`. Paths are `str`. Contents are `list[int]`, one byte value (0 to 255) per element. Failures raise [`FsError`](errors.md).

| Function | What it does |
|---|---|
| `read_file(path)` | the whole file |
| `read_range(path, offset, count)` | up to `count` bytes from `offset`; fewer at the end of the file |
| `read_text(path)` | the file decoded as UTF-8 |
| `write_file(path, data, mode=438)` | create or truncate, then write |
| `write_text(path, text)` | the same with UTF-8 text |
| `append_file(path, data)` | append, creating the file |
| `write_range(path, offset, data)` | write at `offset` without truncating; creates the file, zero fills a gap |
| `truncate(path, size)` | set the length of an existing file; growing adds zeros |
| `write_atomic(path, data, mode=438)` | replace the file in one step |
| `utf8_bytes(text)` | the UTF-8 bytes of a text (from `tigrfs.types`) |

`mode` is Unix permission bits (438 is `0o666`). What it does differs: see [Platforms](platforms.md).

## Read and write

```tigr
import tigrfs_windows as fs

def main() -> int:
    work: str = fs.make_temp_dir("", "demo-")
    log: str = fs.path_join(work, "log.bin")
    fs.write_file(log, [1, 2, 3])
    fs.append_file(log, [4])
    fs.write_range(log, 6, [9])
    print(fs.read_file(log))             # [1, 2, 3, 4, 0, 0, 9]
    print(fs.read_range(log, 2, 3))      # [3, 4, 0]
    fs.truncate(log, 2)
    print(fs.file_size(log))             # 2
    fs.remove_all(work)
    return 0

main()
```

## Atomic write

`write_atomic` creates a temporary file in the same directory, writes it, flushes it to disk and renames it over the target (on Linux it then syncs the directory). A reader sees the old content or the new content, never a mix. If it fails, the temporary file is removed and the target is left as it was. The parent directory must exist.

## Temporary files and directories

| Function | What it does |
|---|---|
| `temp_dir()` | the system temporary directory |
| `make_temp_file(dir_path="", prefix="tmp", suffix="")` | create an empty file with a unique name and return its path |
| `make_temp_dir(dir_path="", prefix="tmp")` | the same for a directory |

An empty `dir_path` means `temp_dir()`. Creation is exclusive, so two callers never get the same file. Nothing is removed automatically.

```tigr
import tigrfs_windows as fs

def main() -> int:
    name: str = fs.make_temp_file("", "upload-", ".part")
    fs.write_text(name, "payload")
    print(fs.path_base(name), fs.read_text(name))
    fs.remove_file(name)
    return 0

main()
```
