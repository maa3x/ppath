package ppath

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestSHA256String(t *testing.T) {
	p := New("testfile.txt")
	defer p.Remove()

	// Write test content to the file
	if err := p.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Calculate the expected SHA256 hash
	expectedHash := sha256.Sum256(testContent)
	expectedHashStr := hex.EncodeToString(expectedHash[:])

	// Get the SHA256 hash from the method
	hashStr := p.SHA256String()

	if hashStr != expectedHashStr {
		t.Errorf("expected %s, got %s", expectedHashStr, hashStr)
	}
}

func TestSHA1String(t *testing.T) {
	p := New("testfile.txt")
	defer p.Remove()

	// Write test content to the file
	if err := p.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Calculate the expected SHA1 hash
	expectedHash := sha1.Sum(testContent)
	expectedHashStr := hex.EncodeToString(expectedHash[:])

	// Get the SHA1 hash from the method
	hashStr := p.SHA1String()

	if hashStr != expectedHashStr {
		t.Errorf("expected %s, got %s", expectedHashStr, hashStr)
	}
}

func TestMD5String(t *testing.T) {
	p := New("testfile.txt")
	defer p.Remove()

	// Write test content to the file
	if err := p.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Calculate the expected MD5 hash
	expectedHash := md5.Sum(testContent)
	expectedHashStr := hex.EncodeToString(expectedHash[:])

	// Get the MD5 hash from the method
	hashStr := p.MD5String()

	if hashStr != expectedHashStr {
		t.Errorf("expected %s, got %s", expectedHashStr, hashStr)
	}
}

func TestXXH64(t *testing.T) {
	p := New("testfile.txt")
	defer p.Remove()

	if err := p.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	hash := p.XXH64()
	if hash == nil {
		t.Errorf("expected non-nil hash")
	}
	if len(hash) == 0 {
		t.Errorf("expected non-empty hash")
	}
}

func TestXXH64String(t *testing.T) {
	p := New("testfile.txt")
	defer p.Remove()

	if err := p.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	hashStr := p.XXH64String()
	if hashStr == "" {
		t.Errorf("expected non-empty hash string")
	}
	if len(hashStr) != 16 {
		t.Errorf("expected 16 character hash string, got %d", len(hashStr))
	}
}
