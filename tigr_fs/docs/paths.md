# Paths

Pure text functions, no file system access. Every function takes a flavour `w`: `True` for Windows rules, `False` for Unix rules. One program can therefore handle paths of either system.

## Go rules: `tigrfs.path`

Ports of Go `path/filepath`:

- Build: `clean(p, w)`, `join(a, b, w)`, `join_list(elems, w)`
- Take apart: `split_dir(p, w)`, `split_file(p, w)`, `base(p, w)`, `dir(p, w)`, `ext(p, w)` (with the dot), `volume_name(p, w)`, `split_list(value, w)` (a `PATH`-like value)
- Test: `is_abs(p, w)`, `is_local(p, w)` (stays inside its starting directory), `match(pattern, name, w)`
- Convert: `rel(base_path, target_path, w)`, `to_slash(p, w)`, `from_slash(p, w)`

Also: `sep(w)`, `is_sep(c, w)`, `same_word(a, b, w)`, `volume_len(p, w)` and `is_reserved_name(name)` (Windows device names such as `CON` or `COM1`).

`rel` raises `ValueError` when there is no relative path; `match` raises `ValueError` for a malformed pattern.

```tigr
import tigrfs.path as P

def main() -> None:
    print(P.clean("a//b/./../c", False))          # a/c
    print(P.join("C:\\data", "x/y.txt", True))    # C:\data\x\y.txt
    print(P.rel("/a/b", "/a/c/d", False))         # ../c/d
    print(P.match("*.tg", "main.tg", False))      # True
    print(P.is_local("../secret", False))         # False
    try:
        P.match("[", "x", False)
    except ValueError as e:
        print(e)                                  # syntax error in pattern

main()
```

## Rust rules: `tigrfs.rustpath`

Ports of Rust `std::path::Path`, which treats paths as components:

`components`, `file_name`, `has_file_name`, `file_stem`, `extension` (without the dot), `has_extension`, `parent`, `has_parent`, `with_extension`, `with_file_name`, `push`, `starts_with`, `ends_with`, `strip_prefix`, `is_absolute`, `has_root`, `prefix_len`, `prefix_kind`.

Where Rust returns `None`, the function returns `""`. Use `has_file_name`, `has_parent`, `has_extension` or `starts_with` to tell that apart from a real empty value.

`components(p, w)` returns a `Components` object with `count()` and the parallel lists `kinds` (`COMP_PREFIX`, `COMP_ROOT`, `COMP_CUR`, `COMP_PARENT`, `COMP_NORMAL`), `texts`, `starts`, `ends`.

```tigr
import tigrfs.rustpath as R

def main() -> None:
    p: str = "/srv/app/archive.tar.gz"
    print(R.file_stem(p, False), R.extension(p, False))   # archive.tar gz
    print(R.with_extension(p, "zip", False))              # /srv/app/archive.tar.zip
    print(R.parent(p, False))                             # /srv/app
    print(R.starts_with(p, "/srv/ap", False))             # False: whole components only
    print(R.strip_prefix(p, "/srv", False))               # app/archive.tar.gz
    print(R.components("C:\\a\\b", True).texts)

main()
```

## Known differences from the originals

- Windows case-insensitive comparison is ASCII only here; Go and Rust fold Unicode.
- `is_reserved_name` also reports `CON.txt` as reserved. Older Windows does; Go asks the operating system.

See [Testing](testing.md) for how these functions are checked against Go and Rust.
