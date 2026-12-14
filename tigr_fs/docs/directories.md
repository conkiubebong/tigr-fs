# Directories

These functions exist in both `tigrfs_windows` and `tigrfs_linux`.

| Function | What it does |
|---|---|
| `create_dir(path)` | one directory; `KIND_EXISTS` if it is there |
| `create_dir_all(path)` | with missing parents; fine if it exists |
| `read_dir(path)` | `list[DirEntry]` (`name`, `kind`), sorted by name, without `.` and `..` |
| `walk(root, max_depth=-1, follow_links=False, contents_first=False)` | `list[WalkEntry]` for a whole tree |
| `remove(path)` | a file or an empty directory |
| `remove_file(path)`, `remove_dir(path)` | only a file (or link), only an empty directory |
| `remove_all(path)` | a whole tree; a missing path is not an error; links are removed, never followed |
| `rename_path(source, target)` | rename; a file replaces an existing file |
| `move_path(source, target)` | rename, or copy then delete across volumes |
| `copy_file(source, target)` | copy one file over `target` |
| `copy_dir(source, target)` | copy a tree; existing files are overwritten, links are recreated as links |
| `dir_size(path)` | total bytes of the regular files below `path` |

`rename_path` fails across volumes (`KIND_CROSS_DEVICE`) and onto a non-empty directory. On Linux, do not call `copy_file` with the same file as source and target: the target is truncated before it is read.

## Walk

The root comes first, then its entries, depth first in name order. A `WalkEntry` has `path`, `name`, `depth` (root is 0), `kind` and `error`. For the root entry `name` is the whole root path.

- `max_depth`: `-1` is unlimited, `0` gives only the root.
- `follow_links`: descend into directory links. Each real directory is entered once, so link loops end.
- `contents_first`: list children before their directory.
- A directory that cannot be listed stays in the result with `error` set, and the walk goes on. A missing root raises `FsError`.

```tigr
import tigrfs_windows as fs
from tigrfs.types import FILE_DIR

def main() -> int:
    work: str = fs.make_temp_dir("", "demo-")
    fs.create_dir_all(fs.path_join(work, "src/sub"))
    fs.write_text(fs.path_join(work, "src/sub/a.txt"), "abc")
    fs.copy_dir(fs.path_join(work, "src"), fs.path_join(work, "copy"))
    fs.move_path(fs.path_join(work, "copy"), fs.path_join(work, "moved"))
    for e in fs.walk(work, 2):
        print(e.depth, e.kind == FILE_DIR, e.name)
    for d in fs.read_dir(work):
        print(d.name, d.is_dir())        # moved True, src True
    print(fs.dir_size(work))             # 6
    fs.remove_all(work)
    return 0

main()
```

## The walker without I/O

`tigrfs.walk.Walker` only decides the order; you supply the listings. This is what both adapters use, and it works for any tree you can list (an archive, a remote server).

```tigr
from tigrfs.types import DirEntry, FILE_DIR, FILE_REGULAR
from tigrfs.walk import Walker

def main() -> None:
    w: Walker = Walker("root", FILE_DIR, -1, False, "/")
    while True:
        d: str = w.next_dir()
        if d == "":
            break
        entries: list[DirEntry] = []
        if d == "root":
            entries = [DirEntry("a", FILE_DIR), DirEntry("z.txt", FILE_REGULAR)]
        w.add_listing(d, entries)      # or w.fail(d, "reason")
    for e in w.ordered():
        print(e.depth, e.path)         # 0 root, 1 root/a, 1 root/z.txt

main()
```

The constructor is `Walker(root, root_kind, max_depth, contents_first, sep)`. Pass the entries already sorted.
