package ppath

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"os"

	"github.com/cespare/xxhash/v2"
)

func (p Path) hashFile(h hash.Hash) []byte {
	f, err := os.Open(string(p))
	if err != nil {
		return nil
	}
	f.WriteTo(h)
	f.Close()
	return h.Sum(nil)
}

func (p Path) MD5() []byte {
	return p.hashFile(md5.New())
}

func (p Path) SHA1() []byte {
	return p.hashFile(sha1.New())
}

func (p Path) SHA256() []byte {
	return p.hashFile(sha256.New())
}

func (p Path) XXH64() []byte {
	return p.hashFile(xxhash.New())
}

func (p Path) hashFileString(h hash.Hash) string {
	if s := p.hashFile(h); len(s) > 0 {
		return hex.EncodeToString(s)
	}
	return ""
}

func (p Path) MD5String() string {
	return p.hashFileString(md5.New())
}

func (p Path) SHA1String() string {
	return p.hashFileString(sha1.New())
}

func (p Path) SHA256String() string {
	return p.hashFileString(sha256.New())
}

func (p Path) XXH64String() string {
	return p.hashFileString(xxhash.New())
}
