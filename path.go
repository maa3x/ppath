package ppath

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Path represents a filesystem path with chainable helper methods.
type Path string

// New joins v using [filepath.Join] and returns a Path.
func New[T ~string](v ...T) Path {
	return Path(filepath.Join(toStrings(v)...))
}

// ThisFile retrieves the path of the source file from which it was invoked.
func ThisFile() Path {
	_, f, _, _ := runtime.Caller(1)
	return New(f)
}

// WD returns the path of the application’s current working directory.
func WD() Path {
	v := "."
	if wd, err := os.Getwd(); err == nil {
		v = wd
	}
	return New(v)
}

// ThisDir retrieves the path of the directory containing the source file from which it was invoked.
func ThisDir() Path {
	_, f, _, ok := runtime.Caller(1)
	if ok {
		return New(f).Dir()
	}
	return WD()
}

// String returns the underlying string value of p.
func (p Path) String() string {
	return string(p)
}

// Join joins v onto p using [filepath.Join].
func (p Path) Join[T ~string](v ...T) Path {
	return New(prepend(string(p), toStrings(v))...)
}

// Base returns the last element of p.
func (p Path) Base() Path {
	return p.callString(filepath.Base)
}

// Dir returns all but the last element of p, typically the path's directory.
func (p Path) Dir() Path {
	return p.callString(filepath.Dir)
}

// NthParent returns the n-th parent directory of p.
func (p Path) NthParent(n int) Path {
	v := p
	for range n {
		v = v.Dir()
	}
	return v
}

// Split splits p immediately following the final Separator, separating it into a directory and file name component.
func (p Path) Split() (dir, file Path) {
	p1, p2 := filepath.Split(string(p))
	return Path(p1), Path(p2)
}

// Segments returns the non-empty path segments split on [os.PathSeparator] and '/'.
func (p Path) Segments() []string {
	return strings.FieldsFunc(string(p), func(r rune) bool {
		return r == os.PathSeparator || r == '/'
	})
}

// Rel returns a relative path that is lexically equivalent to child when joined to p.
func (p Path) Rel[T ~string](child T) (Path, error) {
	rel, err := filepath.Rel(string(p), string(child))
	return Path(rel), err
}

// Abs returns an absolute representation of p.
func (p Path) Abs() (Path, error) {
	abs, err := filepath.Abs(string(p))
	return Path(abs), err
}

// IsChildOf reports whether p is strictly inside parent.
func (p Path) IsChildOf[T ~string](parent T) bool {
	cleanParent := Path(parent).Clean()
	cleanChild := p.Clean()
	rel, err := filepath.Rel(string(cleanParent), string(cleanChild))
	if err != nil {
		return false
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}

// IsParentOf reports whether child is strictly inside p.
func (p Path) IsParentOf[T ~string](child T) bool {
	return Path(child).IsChildOf(p)
}

// IsAbs reports whether the path is absolute.
func (p Path) IsAbs() bool {
	return filepath.IsAbs(string(p))
}

// IsLocal reports whether p is a local path according to [filepath.IsLocal].
func (p Path) IsLocal() bool {
	return filepath.IsLocal(string(p))
}

// IsValid reports whether p is a valid [fs.FS] path.
func (p Path) IsValid() bool {
	return fs.ValidPath(string(p))
}

// Ext returns the file name extension used by p.
func (p Path) Ext() Path {
	return p.callString(filepath.Ext)
}

// BaseWithoutExt returns the base name of p without its final extension.
func (p Path) BaseWithoutExt() Path {
	base := p.Base()
	if base == "." || base == ".." {
		return base
	}
	segs := strings.Split(string(base), ".")
	if len(segs) == 1 || len(segs) == 2 && segs[0] == "" {
		return base
	}
	return Path(strings.Join(segs[:len(segs)-1], "."))
}

// AddExt appends ext (with a leading dot if needed) to p. Empty ext or "." returns p unchanged.
func (p Path) AddExt[T ~string](ext T) Path {
	e := strings.TrimPrefix(string(ext), ".")
	if e == "" {
		return p
	}
	return p + "." + Path(e)
}

// HasExt reports whether p has the given file extension (with or without leading dot).
func (p Path) HasExt[T ~string](ext T) bool {
	base := string(p.Base())
	var actualExt string
	if base != "." && base != ".." {
		actualExt = filepath.Ext(base)
		if actualExt == base && strings.HasPrefix(base, ".") {
			actualExt = ""
		}
	}
	e := string(ext)
	if e == "" {
		return actualExt == ""
	}
	if e[0] != '.' {
		e = "." + e
	}
	return actualExt == e
}

// Contains reports whether p contains sub.
func (p Path) Contains[T ~string](sub T) bool {
	return strings.Contains(string(p), string(sub))
}

// HasPrefix reports whether p begins with prefix.
func (p Path) HasPrefix[T ~string](prefix T) bool {
	return strings.HasPrefix(string(p), string(prefix))
}

// HasSuffix reports whether p ends with suffix.
func (p Path) HasSuffix[T ~string](suffix T) bool {
	return strings.HasSuffix(string(p), string(suffix))
}

// Trim returns p with all leading and trailing white space removed.
func (p Path) Trim() Path {
	return p.callString(strings.TrimSpace)
}

// Match reports whether p matches the shell file name pattern.
func (p Path) Match(pattern string) bool {
	v, err := filepath.Match(pattern, string(p))
	return err == nil && v
}

// VolumeName returns leading volume name of p.
func (p Path) VolumeName() string {
	return filepath.VolumeName(string(p))
}

// Clean returns the shortest path name equivalent to p by purely lexical processing.
func (p Path) Clean() Path {
	return p.callString(filepath.Clean)
}

// Normalize is an alias for Clean.
func (p Path) Normalize() Path {
	return p.Clean()
}

// Localize converts a slash-separated path into an operating system path.
func (p Path) Localize() (Path, error) {
	s, err := filepath.Localize(string(p))
	return Path(s), err
}

// ToSlash returns the result of replacing each separator character in p with a slash ('/').
func (p Path) ToSlash() string {
	return filepath.ToSlash(string(p))
}

// FromSlash returns the result of replacing each slash ('/') character in p with a separator character.
func (p Path) FromSlash() string {
	return filepath.FromSlash(string(p))
}

// HasQuery reports whether p contains a '?' query separator.
func (p Path) HasQuery() bool {
	return strings.Contains(string(p), "?")
}

// WithoutQuery returns p without any '?' query suffix.
func (p Path) WithoutQuery() Path {
	before, _, _ := strings.Cut(string(p), "?")
	return Path(before)
}

// WithQuery returns p with its query string replaced by q, or removed if q is empty.
func (p Path) WithQuery(q string) Path {
	if q == "" {
		return p.WithoutQuery()
	}
	return Path(string(p.WithoutQuery()) + "?" + q)
}

// Query returns the query string after the first '?' in p, or "" if none.
func (p Path) Query() string {
	_, after, _ := strings.Cut(string(p), "?")
	return after
}

// QuerySet sets key k to v in p's query string.
func (p Path) QuerySet(k string, v any) Path {
	if q, err := url.ParseQuery(p.Query()); err == nil {
		q.Set(k, toString(v))
		return p.WithQuery(q.Encode())
	}
	return p
}

// QueryAdd adds key k with value v to p's query string.
func (p Path) QueryAdd(k string, v any) Path {
	if q, err := url.ParseQuery(p.Query()); err == nil {
		q.Add(k, toString(v))
		return p.WithQuery(q.Encode())
	}
	return p
}

// QueryDel deletes key k from p's query string.
func (p Path) QueryDel(k string) Path {
	if q, err := url.ParseQuery(p.Query()); err == nil {
		q.Del(k)
		return p.WithQuery(q.Encode())
	}
	return p
}

// QueryHas reports whether key k exists in p's query string.
func (p Path) QueryHas(k string) bool {
	if q, err := url.ParseQuery(p.Query()); err == nil {
		return q.Has(k)
	}
	return false
}

func (p Path) callString(fn func(string) string) Path {
	return Path(fn(string(p)))
}

func toString(v any) string {
	if v == nil {
		return ""
	}

	switch _v := v.(type) {
	case string:
		return _v
	case Path:
		return string(_v)
	case fmt.Stringer:
		return _v.String()
	default:
		return fmt.Sprint(v)
	}
}

func toStrings[T ~string](values []T) []string {
	parts := make([]string, len(values))
	for i := range values {
		parts[i] = string(values[i])
	}
	return parts
}

func prepend[S ~[]E, E ~string](p E, values S) S {
	return append(S{p}, values...)
}
