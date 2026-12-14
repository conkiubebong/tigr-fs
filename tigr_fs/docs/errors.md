# Errors

A failed call raises `FsError` (from `tigrfs.types`). Lookups such as `exists` and `is_dir` never raise.

| Field | Meaning |
|---|---|
| `op` | the operation, for example `read` or `mkdir`; the name can differ between systems (opening a missing file is `read` on Windows, `open` on Linux) |
| `path` | the path; two-path operations use `source -> target` |
| `code` | the system code: `errno` on Linux, the Win32 error on Windows |
| `kind` | the portable kind below |
| `text` | the system message |

`str(e)` reads `<op> <path>: <text> (os error <code>)`. The methods `is_not_found()`, `is_exists()` and `is_permission()` test the common kinds.

Kinds, the same on both systems: `KIND_OTHER`, `KIND_NOT_FOUND`, `KIND_EXISTS`, `KIND_PERMISSION`, `KIND_NOT_EMPTY`, `KIND_IS_DIR`, `KIND_NOT_DIR`, `KIND_INVALID`, `KIND_BUSY`, `KIND_CROSS_DEVICE`, `KIND_LOOP`, `KIND_NO_SPACE`, `KIND_NAME_TOO_LONG`, `KIND_UNSUPPORTED`.

Test `kind`, not `code`: the codes differ between systems. `kind_of_errno(e)` and `kind_of_win32(e)` do the mapping and are usable on their own.

```tigr
from tigrfs.types import kind_of_errno, kind_of_win32, FsError, KIND_NOT_FOUND

def main() -> None:
    print(kind_of_errno(2) == KIND_NOT_FOUND, kind_of_win32(3) == KIND_NOT_FOUND)   # True True
    e: FsError = FsError("read", "a.txt", 2, KIND_NOT_FOUND, "missing")
    print(e.is_not_found(), e)    # True read a.txt: missing (os error 2)

main()
```

Path functions report bad input with `ValueError` instead: see [Paths](paths.md).
