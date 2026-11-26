package ppath

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"os"

	"github.com/cespare/xxhash/v2"
)

func (p Path) hashFile(h hash.Hash) ([]byte, error) {
	f, err := os.Open(string(p))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", p, err)
	}
	defer f.Close()

	if _, err := f.WriteTo(h); err != nil {
		return nil, fmt.Errorf("hash %s: %w", p, err)
	}
	return h.Sum(nil), nil
}

// MD5 returns the MD5 digest of the file at p.
func (p Path) MD5() ([]byte, error) {
	return p.hashFile(md5.New())
}

// SHA1 returns the SHA-1 digest of the file at p.
func (p Path) SHA1() ([]byte, error) {
	return p.hashFile(sha1.New())
}

// SHA256 returns the SHA-256 digest of the file at p.
func (p Path) SHA256() ([]byte, error) {
	return p.hashFile(sha256.New())
}

// XXH64 returns the XXH64 digest of the file at p.
func (p Path) XXH64() ([]byte, error) {
	return p.hashFile(xxhash.New())
}

func (p Path) hashFileString(h hash.Hash) (string, error) {
	sum, err := p.hashFile(h)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(sum), nil
}

// MD5String returns the hex-encoded MD5 digest of the file at p.
func (p Path) MD5String() (string, error) {
	return p.hashFileString(md5.New())
}

// SHA1String returns the hex-encoded SHA-1 digest of the file at p.
func (p Path) SHA1String() (string, error) {
	return p.hashFileString(sha1.New())
}

// SHA256String returns the hex-encoded SHA-256 digest of the file at p.
func (p Path) SHA256String() (string, error) {
	return p.hashFileString(sha256.New())
}

// XXH64String returns the hex-encoded XXH64 digest of the file at p.
func (p Path) XXH64String() (string, error) {
	return p.hashFileString(xxhash.New())
}
