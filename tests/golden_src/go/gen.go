// Generates golden vectors from Go's path/filepath for the flavour of the host OS.
// Run: go run gen.go > golden_go_<flavour>.txt   (GOOS=linux build, run in WSL, for the Unix flavour)
package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

var common = []string{
	"", ".", "..", "/", "//", "///", "a", "a/", "a//", "/a", "/a/", "//a", "a/b", "a/b/", "a//b", "a/./b", "a/../b",
	"a/b/..", "a/b/../..", "a/b/../../..", "../a", "../..", "../../a/b", "./a", "./", "/..", "/../a", "/a/..", "/a/../..",
	"a/b/c/d", "/a/b/c/d", "/a/b/./c/../d/", "abc/def/../../ghi", "a.b", "a.b/c.d", "a.b.c", ".hidden", "dir/.hidden",
	"dir/.hidden.txt", "file.", "dir/file.", "name.tar.gz", "x/y.z/w", "x/y.z/", "...", "a/.../b", "a b/c d", "é/ü.txt",
	"日本語/ファイル.txt", "a/b\\c", "\\a", "a\\b", "a\\b\\c.txt", "a/b\\..\\c",
	"C:", "C:a", "C:\\", "C:/", "C:\\a", "C:/a/b", "c:\\a\\..\\b", "C:..", "C:.\\a", "C:\\..", "C:a\\..\\..\\b", "a:b", "a/..:b/c",
	"\\\\host\\share", "\\\\host\\share\\", "\\\\host\\share\\a\\b", "//host/share/a/../b", "\\\\host", "\\\\", "\\\\\\a",
	"\\\\?\\C:\\a\\b", "\\\\?\\C:\\", "\\\\?\\UNC\\host\\share\\x", "\\\\.\\COM1", "\\??\\C:\\x", "\\a\\..\\??\\c:\\x",
	"CON", "con.txt", "NUL", "nul ", "COM1", "LPT9", "com0", "aux\\x", "a\\con", "x\\PRN.", "CONIN$", "a:b\\c",
}

var joins = [][]string{
	{}, {""}, {"a"}, {"a", "b"}, {"a", ""}, {"", "a"}, {"", ""}, {"/", "a"}, {"a", "/b"}, {"a/", "b"}, {"a", "../b"},
	{"a", "b", "c"}, {"a", "..", ".."}, {"/a", "..", ".."}, {"", "", "a", "b"}, {"a", "", "b"}, {"C:", "f"}, {"C:", "\\f"},
	{"C:\\", "f"}, {"\\\\", "host", "share"}, {"\\", "??", "x"}, {"\\\\host\\share", "a"}, {"a\\", "\\b"}, {"a", "b:c"}, {"a:", "b"},
	{"/", "/", "a"}, {"//", "a"}, {".", "a"}, {"a", "."}, {"..", "a"},
}

var rels = [][2]string{
	{"a", "a"}, {"a/b", "a/b/c"}, {"a/b/c", "a/b"}, {"a", "b"}, {"a/b", "c/d"}, {"/a", "/b"}, {"/a/b", "/a/c/d"}, {"/", "/a"}, {"/a", "/"},
	{"a", "/b"}, {"/a", "b"}, {"..", "a"}, {"a", ".."}, {"../a", "../b"}, {"a/../b", "b/c"}, {".", "a/b"}, {"a/b", "."}, {"", "a"}, {"a", ""},
	{"C:\\a", "C:\\b"}, {"C:\\a", "D:\\a"}, {"c:\\A\\b", "C:\\a\\B\\c"}, {"C:a", "C:b"}, {"C:\\", "C:\\x\\y"}, {"\\\\h\\s\\a", "\\\\h\\s\\b"}, {"\\\\h\\s", "\\\\h\\s\\a"},
	{"\\\\h\\s\\a", "\\\\h2\\s\\a"}, {"/a/b/c", "/a/d"}, {"a/b/../c", "a/c/d"}, {"a//b", "a/b//c"},
}

var splits = []string{"", "a", "a:b", "a:b:c", "::", ":", "a:", ":a", "C:\\a;D:\\b", "\"C:\\a;b\";D:\\c", "a;b;c", ";", "\"a\";\"b\"", "a;\"b", "/usr/bin:/bin"}

var matchPats = [][2]string{
	{"abc", "abc"}, {"*", "abc"}, {"*c", "abc"}, {"a*", "a"}, {"a*", "abc"}, {"a*", "ab/c"}, {"a*/b", "abc/b"}, {"a*/b", "a/c/b"},
	{"a*b*c*d*e*/f", "axbxcxdxe/f"}, {"a*b*c*d*e*/f", "axbxcxdxexxx/f"}, {"a*b*c*d*e*/f", "axbxcxdxe/xxx/f"}, {"a*b?c*x", "abxbbxdbxebxczzx"},
	{"a*b?c*x", "abxbbxdbxebxczzy"}, {"ab[c]", "abc"}, {"ab[b-d]", "abc"}, {"ab[e-g]", "abc"}, {"ab[^c]", "abc"}, {"ab[^b-d]", "abc"},
	{"ab[^e-g]", "abc"}, {"a\\*b", "a*b"}, {"a\\*b", "ab"}, {"a?b", "a☺b"}, {"a[^a]b", "a☺b"}, {"a???b", "a☺b"}, {"a[^a][^a][^a]b", "a☺b"},
	{"[a-ζ]*", "α"}, {"*[a-ζ]", "A"}, {"a?b", "a/b"}, {"a*b", "a/b"}, {"[\\]a]", "]"}, {"[\\-]", "-"}, {"[x\\-]", "x"}, {"[x\\-]", "-"},
	{"[x\\-]", "z"}, {"[\\-x]", "x"}, {"[\\-x]", "-"}, {"[\\-x]", "a"}, {"[]a]", "]"}, {"[-]", "-"}, {"[x-]", "x"}, {"[-x]", "x"},
	{"\\", "a"}, {"[a-b-c]", "a"}, {"[", "a"}, {"[^", "a"}, {"[^bc", "a"}, {"a[", "a"}, {"a[", "ab"}, {"a[", "x"}, {"a/b[", "x"},
	{"*x", "xxx"}, {"", ""}, {"", "a"}, {"*", ""}, {"a\\b", "a\\b"}, {"a\\b", "ab"}, {"*.txt", "x.txt"}, {"*.txt", "dir/x.txt"}, {"[a-c]x", "bx"},
	{"\\a", "a"}, {"\\\\", "\\"}, {"[\\a]", "a"}, {"a[\\", "a"}, {"[a-", "a"}, {"[a-]", "a"},
}

func esc(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\t", "\\t")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}

func p(op string, args []string, res string) {
	out := []string{op}
	for _, a := range args {
		out = append(out, esc(a))
	}
	out = append(out, esc(res))
	fmt.Println(strings.Join(out, "\t"))
}

func main() {
	for _, s := range common {
		p("clean", []string{s}, filepath.Clean(s))
		p("base", []string{s}, filepath.Base(s))
		p("dir", []string{s}, filepath.Dir(s))
		p("ext", []string{s}, filepath.Ext(s))
		d, f := filepath.Split(s)
		p("splitdir", []string{s}, d)
		p("splitfile", []string{s}, f)
		p("isabs", []string{s}, fmt.Sprint(filepath.IsAbs(s)))
		p("vol", []string{s}, filepath.VolumeName(s))
		p("islocal", []string{s}, fmt.Sprint(filepath.IsLocal(s)))
		p("toslash", []string{s}, filepath.ToSlash(s))
		p("fromslash", []string{s}, filepath.FromSlash(s))
	}
	for _, j := range joins {
		p("join", append([]string{fmt.Sprint(len(j))}, j...), filepath.Join(j...))
	}
	for _, r := range rels {
		x, err := filepath.Rel(r[0], r[1])
		if err != nil {
			x = "ERR"
		}
		p("rel", []string{r[0], r[1]}, x)
	}
	for _, s := range splits {
		l := filepath.SplitList(s)
		p("splitlist", []string{s}, fmt.Sprint(len(l))+"|"+strings.Join(l, "|"))
	}
	for _, m := range matchPats {
		ok, err := filepath.Match(m[0], m[1])
		x := fmt.Sprint(ok)
		if err != nil {
			x = "ERR"
		}
		p("match", []string{m[0], m[1]}, x)
	}
}
