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

type Path string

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

func (p Path) String() string {
	return string(p)
}

func (p Path) Join[T ~string](v ...T) Path {
	return New(prepend(string(p), toStrings(v))...)
}

func (p Path) Base() Path {
	return p.callString(filepath.Base)
}

func (p Path) Dir() Path {
	return p.callString(filepath.Dir)
}

func (p Path) NthParent(n int) Path {
	v := p
	for range n {
		v = v.Dir()
	}
	return v
}

func (p Path) Split() (dir, file Path) {
	p1, p2 := filepath.Split(string(p))
	return Path(p1), Path(p2)
}

func (p Path) Segments() []string {
	return filepath.SplitList(string(p))
}

func (p Path) Rel[T ~string](child T) (Path, error) {
	rel, err := filepath.Rel(string(p), string(child))
	return Path(rel), err
}

func (p Path) Abs() (Path, error) {
	if p.IsAbs() {
		return p, nil
	}

	abs, err := filepath.Abs(string(p))
	return Path(abs), err
}

func (p Path) IsChildOf[T ~string](parent T) bool {
	cleanParent := Path(parent).Clean()
	return strings.HasPrefix(string(p.Clean()), string(cleanParent))
}

func (p Path) IsParentOf[T ~string](child T) bool {
	return Path(child).IsChildOf(p)
}

func (p Path) IsAbs() bool {
	return filepath.IsAbs(string(p))
}

func (p Path) IsLocal() bool {
	return filepath.IsLocal(string(p))
}

func (p Path) IsValid() bool {
	return fs.ValidPath(string(p))
}

func (p Path) Ext() Path {
	return p.callString(filepath.Ext)
}

func (p Path) BaseWithoutExt() Path {
	base := p.Base()
	segs := strings.Split(string(base), ".")
	if len(segs) == 1 || len(segs) == 2 && segs[0] == "" {
		return base
	}
	return Path(strings.Join(segs[:len(segs)-1], "."))
}

func (p Path) AddExt[T ~string](ext T) Path {
	return p + "." + Path(strings.TrimPrefix(string(ext), "."))
}

func (p Path) HasExt[T ~string](ext T) bool {
	if ext == "" {
		return true
	}
	if ext[0] != '.' {
		ext = "." + ext
	}
	return strings.HasSuffix(string(p), string(ext))
}

func (p Path) Contains[T ~string](sub T) bool {
	return strings.Contains(string(p), string(sub))
}

func (p Path) HasPrefix[T ~string](prefix T) bool {
	return strings.HasPrefix(string(p), string(prefix))
}

func (p Path) HasSuffix[T ~string](suffix T) bool {
	return strings.HasSuffix(string(p), string(suffix))
}

func (p Path) Trim() Path {
	return p.callString(strings.TrimSpace)
}

func (p Path) Match(pattern string) bool {
	v, err := filepath.Match(pattern, string(p))
	return err == nil && v
}

func (p Path) VolumeName() string {
	return filepath.VolumeName(string(p))
}

func (p Path) Clean() Path {
	return p.callString(filepath.Clean)
}

func (p Path) Normalize() Path {
	return p.Clean()
}

func (p Path) Localize() (Path, error) {
	s, err := filepath.Localize(string(p))
	return Path(s), err
}

func (p Path) ToSlash() string {
	return filepath.ToSlash(string(p))
}

func (p Path) FromSlash() string {
	return filepath.FromSlash(string(p))
}

func (p Path) HasQuery() bool {
	return strings.Contains(string(p), "?")
}

func (p Path) WithoutQuery() Path {
	if !p.HasQuery() {
		return p
	}
	return Path(strings.Split(string(p), "?")[0])
}

func (p Path) WithQuery(q string) Path {
	if q == "" {
		return p.WithoutQuery()
	}
	return Path(string(p.WithoutQuery()) + "?" + q)
}

func (p Path) Query() string {
	if !p.HasQuery() {
		return ""
	}
	return strings.Split(string(p), "?")[1]
}

func (p Path) QuerySet(k string, v any) Path {
	if q, err := url.ParseQuery(p.Query()); err == nil {
		q.Set(k, toString(v))
		return p.WithQuery(q.Encode())
	}
	return p
}

func (p Path) QueryAdd(k string, v any) Path {
	if q, err := url.ParseQuery(p.Query()); err == nil {
		q.Add(k, toString(v))
		return p.WithQuery(q.Encode())
	}
	return p
}

func (p Path) QueryDel(k string) Path {
	if q, err := url.ParseQuery(p.Query()); err == nil {
		q.Del(k)
		return p.WithQuery(q.Encode())
	}
	return p
}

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
