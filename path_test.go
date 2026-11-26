package ppath

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

var testContent = []byte("test content")

func TestNew(t *testing.T) {
	p := New("a", "b", "c")
	expected := filepath.Join("a", "b", "c")
	if p.String() != expected {
		t.Errorf("expected %s, got %s", expected, p.String())
	}
}

func TestJoin(t *testing.T) {
	p := New("a", "b")
	p = p.Join("c", "d")
	expected := filepath.Join("a", "b", "c", "d")
	if p.String() != expected {
		t.Errorf("expected %s, got %s", expected, p.String())
	}
}

func TestBase(t *testing.T) {
	p := New("a", "b", "c")
	expected := "c"
	if p.Base().String() != expected {
		t.Errorf("expected %s, got %s", expected, p.Base().String())
	}
}

func TestDir(t *testing.T) {
	p := New("a", "b", "c")
	expected := filepath.Join("a", "b")
	if p.Dir().String() != expected {
		t.Errorf("expected %s, got %s", expected, p.Dir().String())
	}
}

func TestNthParent(t *testing.T) {
	p := New("a", "b", "c", "d")
	expected := filepath.Join("a", "b")
	if p.NthParent(2).String() != expected {
		t.Errorf("expected %s, got %s", expected, p.NthParent(2).String())
	}
}

func TestExt(t *testing.T) {
	p := New("a", "b", "c.txt")
	expected := ".txt"
	if p.Ext().String() != expected {
		t.Errorf("expected %s, got %s", expected, p.Ext().String())
	}
}

func TestSplit(t *testing.T) {
	p := New("a", "b", "c.txt")
	dir, file := p.Split()
	expectedDir, expectedFile := filepath.Split(filepath.Join("a", "b", "c.txt"))
	if dir.String() != expectedDir || file.String() != expectedFile {
		t.Errorf("expected (%s, %s), got (%s, %s)", expectedDir, expectedFile, dir.String(), file.String())
	}
}

func TestRel(t *testing.T) {
	p := New("a", "b")
	c := New("a", "b", "c", "d")
	expected := filepath.Join("c", "d")
	rel, err := p.Rel(c)
	if err != nil || rel.String() != expected {
		t.Errorf("expected %s, got %s, error: %v", expected, rel.String(), err)
	}
}

func TestIsAbs(t *testing.T) {
	p := New("/absolute/path")
	if !p.IsAbs() {
		t.Errorf("expected path to be absolute")
	}
}

func TestIsLocal(t *testing.T) {
	p := New("relative/path")
	if !p.IsLocal() {
		t.Errorf("expected path to be local")
	}
}

func TestIsValid(t *testing.T) {
	p := New("valid/path")
	if !p.IsValid() {
		t.Errorf("expected path to be valid")
	}
}

func TestMatch(t *testing.T) {
	p := New("testfile.txt")
	if !p.Match("*.txt") {
		t.Errorf("expected path to match pattern")
	}
}

func TestVolumeName(t *testing.T) {
	p := New("C:\\path\\to\\file")
	expected := ""
	if runtime.GOOS == "windows" {
		expected = "C:"
	}
	if p.VolumeName() != expected {
		t.Errorf("expected %s, got %s", expected, p.VolumeName())
	}
}

func TestBaseWithoutExt(t *testing.T) {
	tests := []struct {
		input    Path
		expected string
	}{
		{New("."), "."},
		{New(".."), ".."},
		{New("a", "b", "c.txt"), "c"},
		{New("a", "b", "c.tar.gz"), "c.tar"},
		{New("a", "b", "c"), "c"},
		{New("a", "b", ".hiddenfile"), ".hiddenfile"},
		{New("a", "b", "c.d.e.f"), "c.d.e"},
	}

	for _, test := range tests {
		result := test.input.BaseWithoutExt()
		if result.String() != test.expected {
			t.Errorf("expected %s, got %s", test.expected, result.String())
		}
	}
}

func TestIsChildOf(t *testing.T) {
	tests := []struct {
		child    Path
		parent   Path
		expected bool
	}{
		{New("a/b/c"), New("a/b"), true},
		{New("a/b/c"), New("a/b/c"), false},
		{New("a/b/c"), New("a/b/c/d"), false},
		{New("a/b/c"), New("a/b/x"), false},
		{New("/a/b/c"), New("/a/b"), true},
		{New("/a/b/c"), New("/a/b/c"), false},
		{New("/a/b/c"), New("/a/b/c/d"), false},
		{New("/a/b/c"), New("/a/b/x"), false},
		{New("/foo/bar_baz"), New("/foo/bar"), false},
		{New("..a"), New("."), true},
	}

	for _, test := range tests {
		result := test.child.IsChildOf(test.parent)
		if result != test.expected {
			t.Errorf("expected %v, got %v for child %s and parent %s", test.expected, result, test.child, test.parent)
		}
	}
}

func TestIsParentOf(t *testing.T) {
	tests := []struct {
		parent   Path
		child    Path
		expected bool
	}{
		{New("a/b"), New("a/b/c"), true},
		{New("a/b/c"), New("a/b/c"), false},
		{New("a/b/c/d"), New("a/b/c"), false},
		{New("a/b/x"), New("a/b/c"), false},
		{New("/a/b"), New("/a/b/c"), true},
		{New("/a/b/c"), New("/a/b/c"), false},
		{New("/a/b/c/d"), New("/a/b/c"), false},
		{New("/a/b/x"), New("/a/b/c"), false},
		{New("/foo/bar"), New("/foo/bar_baz"), false},
	}

	for _, test := range tests {
		result := test.parent.IsParentOf(test.child)
		if result != test.expected {
			t.Errorf("expected %v, got %v for parent %s and child %s", test.expected, result, test.parent, test.child)
		}
	}
}

func TestThisDir(t *testing.T) {
	// Test that ThisDir returns the directory of the current file
	expected := WD().String()
	thisDir := ThisDir().String()
	if thisDir != expected {
		t.Errorf("expected %s, got %s", expected, thisDir)
	}

	// Test that ThisDir returns the correct directory when called from another function
	func() {
		expected := WD().String()
		thisDir := ThisDir().String()
		if thisDir != expected {
			t.Errorf("expected %s, got %s", expected, thisDir)
		}
	}()
}

func TestIsEqual(t *testing.T) {
	t.Run("SamePaths", func(t *testing.T) {
		p1 := New("test.txt")
		p2 := New("test.txt")

		if !p1.IsEqual(p2) {
			t.Errorf("expected paths to be equal")
		}
	})

	t.Run("DifferentPaths", func(t *testing.T) {
		p1 := New("test1.txt")
		p2 := New("test2.txt")

		if p1.IsEqual(p2) {
			t.Errorf("expected paths to be different")
		}
	})

	t.Run("RelativeAndAbsoluteSame", func(t *testing.T) {
		p1 := New("test.txt")
		abs, _ := p1.Abs()

		if !p1.IsEqual(abs) {
			t.Errorf("expected relative and absolute paths to be equal")
		}
	})

	t.Run("RelativeAndUncleanedAbsoluteSame", func(t *testing.T) {
		wd, err := os.Getwd()
		if err != nil {
			t.Fatalf("os.Getwd: %v", err)
		}
		p1 := New("sub", "test.txt")
		uncleaned := Path(wd + string(filepath.Separator) + "sub" + string(filepath.Separator) + ".." + string(filepath.Separator) + "sub" + string(filepath.Separator) + "test.txt")
		if !p1.IsEqual(uncleaned) {
			t.Errorf("expected %q and %q to be equal", p1, uncleaned)
		}
	})

	t.Run("AbsCleansAbsolutePath", func(t *testing.T) {
		base, err := Path(".").Abs()
		if err != nil {
			t.Fatalf("Abs: %v", err)
		}
		dirty := Path(string(base) + string(filepath.Separator) + "a" + string(filepath.Separator) + ".." + string(filepath.Separator) + "b")
		got, err := dirty.Abs()
		if err != nil {
			t.Fatalf("dirty.Abs: %v", err)
		}
		want := base.Join("b")
		if got != want {
			t.Errorf("expected %q, got %q", want, got)
		}
	})
}

func TestHasPrefix(t *testing.T) {
	tests := []struct {
		path     Path
		prefix   string
		expected bool
	}{
		{New("/home/user/file.txt"), "/home", true},
		{New("/home/user/file.txt"), "/var", false},
		{New("relative/path"), "relative", true},
		{New("relative/path"), "absolute", false},
	}

	for _, test := range tests {
		result := test.path.HasPrefix(test.prefix)
		if result != test.expected {
			t.Errorf("expected %v for path %s with prefix %s, got %v", test.expected, test.path, test.prefix, result)
		}
	}
}

func TestHasSuffix(t *testing.T) {
	tests := []struct {
		path     Path
		suffix   string
		expected bool
	}{
		{New("/home/user/file.txt"), ".txt", true},
		{New("/home/user/file.txt"), ".pdf", false},
		{New("document.pdf"), ".pdf", true},
		{New("document"), ".pdf", false},
	}

	for _, test := range tests {
		result := test.path.HasSuffix(test.suffix)
		if result != test.expected {
			t.Errorf("expected %v for path %s with suffix %s, got %v", test.expected, test.path, test.suffix, result)
		}
	}
}

func TestHasExt(t *testing.T) {
	tests := []struct {
		path     Path
		ext      string
		expected bool
	}{
		{New("file.txt"), ".txt", true},
		{New("file.txt"), "txt", true},
		{New("file.pdf"), ".txt", false},
		{New("file.txt"), "", false},
		{New("file"), "", true},
		{New("file.tar.gz"), ".gz", true},
		{Path(".bashrc"), "bashrc", false},
		{Path("."), ".", false},
		{Path(".."), ".", false},
		{Path(".."), "", true},
	}

	for _, test := range tests {
		result := test.path.HasExt(test.ext)
		if result != test.expected {
			t.Errorf("expected %v for path %s with ext %s, got %v", test.expected, test.path, test.ext, result)
		}
	}
}

func TestAddExt(t *testing.T) {
	tests := []struct {
		path     Path
		ext      string
		expected string
	}{
		{New("file"), "txt", "file.txt"},
		{New("file"), ".txt", "file.txt"},
		{New("file"), "", "file"},
		{New("file"), ".", "file"},
	}

	for _, test := range tests {
		result := test.path.AddExt(test.ext)
		if result.String() != test.expected {
			t.Errorf("expected %s for path %s with ext %s, got %s", test.expected, test.path, test.ext, result)
		}
	}
}

func TestContains(t *testing.T) {
	tests := []struct {
		path     Path
		sub      string
		expected bool
	}{
		{New("/home/user/documents"), "user", true},
		{New("/home/user/documents"), "admin", false},
		{New("test_file.txt"), "test", true},
		{New("test_file.txt"), "demo", false},
	}

	for _, test := range tests {
		result := test.path.Contains(test.sub)
		if result != test.expected {
			t.Errorf("expected %v for path %s with substring %s, got %v", test.expected, test.path, test.sub, result)
		}
	}
}

func TestTrim(t *testing.T) {
	tests := []struct {
		input    Path
		expected string
	}{
		{New("  /path/to/file  "), "/path/to/file"},
		{New("\t/path/to/file\n"), "/path/to/file"},
		{New("/path/to/file"), "/path/to/file"},
		{New("  "), ""},
	}

	for _, test := range tests {
		result := test.input.Trim()
		if result.String() != test.expected {
			t.Errorf("expected %s, got %s", test.expected, result.String())
		}
	}
}

func TestClean(t *testing.T) {
	tests := []struct {
		input    Path
		expected string
	}{
		{New("a/b/../c"), filepath.Clean("a/b/../c")},
		{New("a//b//c"), filepath.Clean("a//b//c")},
		{New("./a/b"), filepath.Clean("./a/b")},
		{New("a/./b"), filepath.Clean("a/./b")},
	}

	for _, test := range tests {
		result := test.input.Clean()
		if result.String() != test.expected {
			t.Errorf("expected %s, got %s", test.expected, result.String())
		}
	}
}

func TestTemp(t *testing.T) {
	p := Temp[string]()
	if p.String() == "" {
		t.Fatalf("expected non-empty path")
	}
	if !p.IsChildOf(os.TempDir()) {
		t.Errorf("expected %q to be a strict child of %q", p, os.TempDir())
	}
}

func TestSegments(t *testing.T) {
	if runtime.GOOS == "windows" {
		p := New("C:\\path\\to\\file")
		segments := p.Segments()
		expected := []string{"C:", "path", "to", "file"}
		if len(segments) != len(expected) {
			t.Fatalf("expected %d segments on Windows, got %d (%v)", len(expected), len(segments), segments)
		}
		for i := range expected {
			if segments[i] != expected[i] {
				t.Errorf("segment %d: expected %q, got %q", i, expected[i], segments[i])
			}
		}
	} else {
		p := New("/usr/local/bin")
		segments := p.Segments()
		expected := []string{"usr", "local", "bin"}
		if len(segments) != len(expected) {
			t.Fatalf("expected %d segments on Unix, got %d (%v)", len(expected), len(segments), segments)
		}
		for i := range expected {
			if segments[i] != expected[i] {
				t.Errorf("segment %d: expected %q, got %q", i, expected[i], segments[i])
			}
		}

		if got := Path("").Segments(); len(got) != 0 {
			t.Errorf("expected 0 segments for empty path, got %v", got)
		}
		if got := Path("/").Segments(); len(got) != 0 {
			t.Errorf("expected 0 segments for root path, got %v", got)
		}
	}

	slash := Path("a/b/c").Segments()
	if len(slash) != 3 || slash[0] != "a" || slash[1] != "b" || slash[2] != "c" {
		t.Errorf("expected [a b c] for slash path, got %v", slash)
	}
}

func TestQueryHas(t *testing.T) {
	tests := []struct {
		path     Path
		key      string
		expected bool
	}{
		{New("/example/path/for/test?foo=bar"), "foo", true},
		{New("/example/path/for/test?foo=bar&baz=qux"), "baz", true},
		{New("/example/path/for/test?foo=bar&baz=qux"), "quux", false},
		{New("/example/path/for/test"), "foo", false},
		{New("/example/path/for/test?foo="), "foo", true},
	}

	for _, test := range tests {
		result := test.path.QueryHas(test.key)
		if result != test.expected {
			t.Errorf("expected %v, got %v for path %s and key %s", test.expected, result, test.path, test.key)
		}
	}
}

func TestQueryDel(t *testing.T) {
	tests := []struct {
		path     Path
		key      string
		expected string
	}{
		{New("/example/path/for/test?foo=bar"), "foo", "/example/path/for/test"},
		{New("/example/path/for/test?foo=bar&baz=qux"), "foo", "/example/path/for/test?baz=qux"},
		{New("/example/path/for/test?foo=bar&baz=qux"), "baz", "/example/path/for/test?foo=bar"},
		{New("/example/path/for/test?foo=bar&baz=qux"), "quux", "/example/path/for/test?baz=qux&foo=bar"},
		{New("/example/path/for/test"), "foo", "/example/path/for/test"},
		{New("/example/path/for/test?foo="), "foo", "/example/path/for/test"},
	}

	for _, test := range tests {
		result := test.path.QueryDel(test.key)
		if result.String() != test.expected {
			t.Errorf("expected %s, got %s for path %s and key %s", test.expected, result.String(), test.path, test.key)
		}
	}
}

func TestQueryAdd(t *testing.T) {
	tests := []struct {
		path     Path
		key      string
		value    any
		expected string
	}{
		{New("/example/path/for/test"), "foo", "bar", "/example/path/for/test?foo=bar"},
		{New("/example/path/for/test?foo=bar"), "baz", "qux", "/example/path/for/test?baz=qux&foo=bar"},
		{New("/example/path/for/test?foo=bar"), "foo", "baz", "/example/path/for/test?foo=bar&foo=baz"},
		{New("/example/path/for/test"), "foo", 123, "/example/path/for/test?foo=123"},
		{New("/example/path/for/test?foo=bar"), "baz", true, "/example/path/for/test?baz=true&foo=bar"},
	}

	for _, test := range tests {
		result := test.path.QueryAdd(test.key, test.value)
		if result.String() != test.expected {
			t.Errorf("expected %s, got %s for path %s, key %s, and value %v", test.expected, result.String(), test.path, test.key, test.value)
		}
	}
}

func TestQuerySet(t *testing.T) {
	tests := []struct {
		path     Path
		key      string
		value    any
		expected string
	}{
		{New("/example/path/for/test"), "foo", "bar", "/example/path/for/test?foo=bar"},
		{New("/example/path/for/test?foo=bar"), "baz", "qux", "/example/path/for/test?baz=qux&foo=bar"},
		{New("/example/path/for/test?foo=bar"), "foo", "baz", "/example/path/for/test?foo=baz"},
		{New("/example/path/for/test"), "foo", 123, "/example/path/for/test?foo=123"},
		{New("/example/path/for/test?foo=bar"), "baz", true, "/example/path/for/test?baz=true&foo=bar"},
	}

	for _, test := range tests {
		result := test.path.QuerySet(test.key, test.value)
		if result.String() != test.expected {
			t.Errorf("expected %s, got %s for path %s, key %s, and value %v", test.expected, result.String(), test.path, test.key, test.value)
		}
	}
}

func TestQuery(t *testing.T) {
	tests := []struct {
		path     Path
		expected string
	}{
		{New("/example/path/for/test?foo=bar"), "foo=bar"},
		{New("/example/path/for/test?foo=bar&baz=qux"), "foo=bar&baz=qux"},
		{New("/example/path/for/test"), ""},
		{New("/example/path/for/test?"), ""},
		{New("/example/path/for/test?foo="), "foo="},
		{New("/example/path/for/test?a=1?2"), "a=1?2"},
	}

	for _, test := range tests {
		result := test.path.Query()
		if result != test.expected {
			t.Errorf("expected %s, got %s for path %s", test.expected, result, test.path)
		}
	}
}

func TestWithQuery(t *testing.T) {
	tests := []struct {
		path     Path
		query    string
		expected string
	}{
		{New("/example/path/for/test"), "foo=bar", "/example/path/for/test?foo=bar"},
		{New("/example/path/for/test?existing=query"), "foo=bar", "/example/path/for/test?foo=bar"},
		{New("/example/path/for/test"), "", "/example/path/for/test"},
		{New("/example/path/for/test?existing=query"), "", "/example/path/for/test"},
		{New("/example/path/for/test"), "foo=bar&baz=qux", "/example/path/for/test?foo=bar&baz=qux"},
	}

	for _, test := range tests {
		result := test.path.WithQuery(test.query)
		if result.String() != test.expected {
			t.Errorf("expected %s, got %s for path %s and query %s", test.expected, result.String(), test.path, test.query)
		}
	}
}

func TestWithoutQuery(t *testing.T) {
	tests := []struct {
		path     Path
		expected string
	}{
		{New("/example/path/for/test?foo=bar"), "/example/path/for/test"},
		{New("/example/path/for/test?foo=bar&baz=qux"), "/example/path/for/test"},
		{New("/example/path/for/test"), "/example/path/for/test"},
		{New("/example/path/for/test?"), "/example/path/for/test"},
		{New("/example/path/for/test?foo="), "/example/path/for/test"},
		{New("/example/path/for/test?a=1?2"), "/example/path/for/test"},
	}

	for _, test := range tests {
		result := test.path.WithoutQuery()
		if result.String() != test.expected {
			t.Errorf("expected %s, got %s for path %s", test.expected, result.String(), test.path)
		}
	}
}

func TestHasQuery(t *testing.T) {
	tests := []struct {
		path     Path
		expected bool
	}{
		{New("/example/path/for/test?foo=bar"), true},
		{New("/example/path/for/test?foo=bar&baz=qux"), true},
		{New("/example/path/for/test"), false},
		{New("/example/path/for/test?"), true},
		{New("/example/path/for/test?foo="), true},
	}

	for _, test := range tests {
		result := test.path.HasQuery()
		if result != test.expected {
			t.Errorf("expected %v, got %v for path %s", test.expected, result, test.path)
		}
	}
}
