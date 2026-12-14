# Testing and performance

## Run the tests

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File tests\run_tests.ps1 [-Daomai <daomai.exe>] [-NoLinux]
```

It runs on Windows (`daomai run` for the pure tests, a native build of the adapter suite) and, unless `-NoLinux`, cross-builds with `--target linux-x64` and runs in WSL Debian, with the fixture on the Windows drive and again on ext4 in `/tmp`. The script installs `tigr-win32` into `modules/` if it is missing.

| Test | Checks | What |
|---|---|---|
| `test_path_go.tg` | 2,304 (1,152 per flavour) | `tigrfs.path` against `path/filepath` of Go 1.27.4 |
| `test_path_rust.tg` | 2,328 | `tigrfs.rustpath` against Rust 1.100.1 `std::path` |
| `test_package.tg` | 22 | the `tigr_fs` package re-exports |
| `test_fs.tg` | 301 on Windows, 311 on Linux | real files and folders: every byte value, 3 MB and 70 KB files, ranges, append, sparse write, truncate, listing, walk options, errors by kind, rename, copy and move trees, atomic write, 60 temporary files, mtime, read-only files, links, Unicode names, long paths, junctions (Windows), files made by PowerShell read by Tigr and files written by Tigr checked by PowerShell |

The golden files `tests/golden_go_*.txt` and `tests/golden_rust_*.txt` come from `tests/golden_src/go/gen.go` and `tests/golden_src/rust` (Rust std on the Windows host for the Windows flavour; the same program built for `x86_64-unknown-linux-musl` and run in WSL for the Unix flavour).

The tests run on Windows 10 x64 (compiler 0.2.4) and Debian under WSL2. See [Platforms](platforms.md) for what is not covered.

## Performance

`tests/bench_fs.tg`, release builds, 8 MiB file, 4 KiB atomic writes, 500 small files. Recorded on the author's machine; speeds depend on the disk.

| | Windows (NTFS) | Linux ext4 (WSL) |
|---|---|---|
| `write_file` | 258 MiB/s | 421 MiB/s |
| `read_file` (into `list[int]`) | 85 MiB/s | 106 MiB/s |
| `write_atomic` 4 KiB | 457 files/s | 214 files/s (with `fsync`) |
| create small files | 592 files/s | 10,204 files/s |
| `remove_all` | 4,563 entries/s | 50,200 entries/s |

`read_file` is limited by building a `list[int]`, not by the disk.

The benchmark source contains the placeholder `tigrfs_ADAPTER`: replace it with `tigrfs_windows` or `tigrfs_linux` before building, as `run_tests.ps1` does for the test.
