// Golden vectors for tigrfs.path from Rust std::path: built for the host (Windows flavour) and for
// x86_64-unknown-linux-musl and run in WSL (Unix flavour).
// Run: cargo run --release > ../../golden_rust_windows.txt ; cargo build --release --target x86_64-unknown-linux-musl, then run the binary in WSL > ../../golden_rust_unix.txt
use std::path::{Path, PathBuf, Component};


const PATHS: &[&str] = &[
    "", ".", "..", "/", "//", "a", "a/", "a//", "/a", "/a/", "//a", "a/b", "a/b/", "a//b", "a/./b", "a/../b", "a/b/..", "../a", "./a", "./", "/..", "a/.", "a/b/.",
    "foo.txt", "foo.", ".bashrc", ".bashrc.bak", "a.b.c", "dir/foo.tar.gz", "dir/.hidden", "dir/..", "dir/.", "dir/foo.", "...", "a/.../b", "é/ü.txt", "x.y/z", "x.y/", "/a/b/c",
    "a\\b", "a\\b\\c.txt", "\\a", "\\\\", "C:", "C:a", "C:\\", "C:/", "C:\\a", "C:/a/b", "c:\\a\\b.txt", "C:..", "C:.\\a", "C:\\..",
    "\\\\host\\share", "\\\\host\\share\\", "\\\\host\\share\\a\\b", "//host/share/a", "\\\\?\\C:\\a\\b", "\\\\?\\C:\\", "\\\\.\\COM1", "1:\\a", "ab:\\a",
];
const EXTS: &[&str] = &["", "rs", "tar.gz", "x"];
const NAMES: &[&str] = &["new", "new.txt", "", "a/b", "/abs", "C:\\abs", "\\rooted"];
const PAIRS: &[(&str, &str)] = &[
    ("a/b/c", "a"), ("a/b/c", "a/b"), ("a/b/c", "a/b/c"), ("a/b/c", "a/b/c/d"), ("a/b/c", "b"), ("/a/b", "/"), ("/a/b", "a"), ("a//b/./c", "a/b"), ("a/b/", "a/b"),
    ("a/b/c", "c"), ("a/b/c", "b/c"), ("a/b/c", ""), ("", ""), ("/", "/"), ("./a", "a"), ("./a", "."), ("a", "./a"), ("a/b.txt", "b.txt"), ("a/b.txt", "b"),
    ("C:\\a\\b", "C:\\a"), ("c:\\a\\b", "C:\\a"), ("C:\\a\\b", "D:\\a"), ("C:\\a\\b", "\\a"), ("C:\\a\\b", "a\\b"), ("C:\\a\\b", "b"), ("\\\\h\\s\\a", "\\\\h\\s"),
    ("a\\b\\c", "a/b"), ("A\\B", "a\\b"), ("C:", "C:"), ("C:a", "C:"),
];
const PUSHES: &[(&str, &str)] = &[
    ("a", "b"), ("a/", "b"), ("", "b"), ("/", "b"), ("a", "/b"), ("a", ""), ("a", "../b"), ("a/b", "c/d"),
    ("C:", "f"), ("C:\\", "f"), ("C:\\a", "f"), ("C:a", "f"), ("C:\\a", "\\f"), ("C:\\a", "D:\\f"), ("C:\\a", "D:f"), ("a", "C:\\f"), ("\\\\h\\s", "x"), ("\\\\h\\s\\", "x"),
    ("a\\", "b"), ("a", "\\b"),
];

fn esc(s: &str) -> String { s.replace('\\', "\\\\").replace('\t', "\\t").replace('\n', "\\n") }
fn line(op: &str, args: &[&str], res: &str) {
    let mut v = vec![op.to_string()];
    for a in args { v.push(esc(a)); }
    v.push(esc(res));
    println!("{}", v.join("\t"));
}
fn ob(o: Option<String>) -> String { match o { Some(s) => format!("S{}", s), None => "N".to_string() } }

fn main() {
    for p in PATHS {
        let path = Path::new(p);
        let comps: Vec<String> = path.components().map(|c| match c {
            Component::Prefix(x) => format!("P:{}", x.as_os_str().to_string_lossy()),
            Component::RootDir => "R:".to_string(),
            Component::CurDir => "C:.".to_string(),
            Component::ParentDir => "D:..".to_string(),
            Component::Normal(s) => format!("N:{}", s.to_string_lossy()),
        }).collect();
        line("components", &[p], &comps.join("|"));
        line("file_name", &[p], &ob(path.file_name().map(|s| s.to_string_lossy().into_owned())));
        line("file_stem", &[p], &ob(path.file_stem().map(|s| s.to_string_lossy().into_owned())));
        line("extension", &[p], &ob(path.extension().map(|s| s.to_string_lossy().into_owned())));
        line("parent", &[p], &ob(path.parent().map(|s| s.to_string_lossy().into_owned())));
        line("is_absolute", &[p], &path.is_absolute().to_string());
        for e in EXTS { line("with_extension", &[p, e], &path.with_extension(e).to_string_lossy()); }
        for n in NAMES { line("with_file_name", &[p, n], &path.with_file_name(n).to_string_lossy()); }
    }
    for (a, b) in PAIRS {
        let (pa, pb) = (Path::new(a), Path::new(b));
        line("strip_prefix", &[a, b], &ob(pa.strip_prefix(pb).ok().map(|s| s.to_string_lossy().into_owned())));
        line("starts_with", &[a, b], &pa.starts_with(pb).to_string());
        line("ends_with", &[a, b], &pa.ends_with(pb).to_string());
    }
    for (a, b) in PUSHES {
        let mut pb = PathBuf::from(a);
        pb.push(b);
        line("push", &[a, b], &pb.to_string_lossy());
    }
}

