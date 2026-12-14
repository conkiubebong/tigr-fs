# Troubleshooting

| Symptom | Cause and fix |
|---|---|
| A program using `tigrfs_windows` does not work under `daomai run` | `daomai run` cannot call `kernel32`; use `daomai build`. |
| Modules `win32.file` and friends are not found | Run `daomai install tigr-win32-0.1.0`; DaoMai 0.2.4 does not install dependencies. |
| A Linux program traps at start, or a Windows exe does not load | The program imports the adapter of the other system (also indirectly). Import only the one that matches the target. |
| `make_symlink` fails with os error 1314 | Windows: enable Developer Mode or run with the privilege. |
| `rename_path` fails with `KIND_CROSS_DEVICE` | Source and target are on different volumes; use `move_path`. |
| `write_atomic` or `write_file` fails with `KIND_NOT_FOUND` | The parent directory is missing; call `create_dir_all` first. |
| `read_file` is slow on big files | The result is a `list[int]`, which costs more than the disk. Use `read_range` to work in pieces. |
