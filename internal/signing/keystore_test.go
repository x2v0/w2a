package signing

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoadKeystore_PEM_Hipp: Generate -> LoadKeystore(PEM) -> cert+key.
func TestLoadKeystore_PEM_Hipp(t *testing.T) {
	dir := t.TempDir()
	key := filepath.Join(dir, "key.pem")
	if err := Generate(key, GenerateOpts{}); err != nil {
		t.Fatalf("generate: %v", err)
	}
	leaf, rk, err := LoadKeystore(key, "")
	if err != nil {
		t.Fatalf("LoadKeystore(PEM): %v", err)
	}
	if leaf == nil || rk == nil {
		t.Fatal("nil cert or key")
	}
}

// TestLoadKeystore_PKCS12_Hipp: real ~/.config/w2a/keystore.p12 (AES-256/PBKDF2-SHA256).
// Skip if absent or password wrong (Hipp: fail if real p12 broken).
func TestLoadKeystore_PKCS12_Hipp(t *testing.T) {
	p := os.Getenv("WTA_TEST_P12")
	if p == "" {
		home, _ := os.UserHomeDir()
		p = filepath.Join(home, ".config", "w2a", "keystore.p12")
	}
	if _, err := os.Stat(p); err != nil {
		t.Skip("no p12: " + p)
	}
	leaf, rk, err := LoadKeystore(p, "ihepsuka")
	if err != nil {
		t.Fatalf("LoadKeystore(PKCS12): %v", err)
	}
	if leaf == nil || rk == nil {
		t.Fatal("nil cert or key")
	}
	t.Logf("cert CN=%s, key bits=%d", leaf.Subject.CommonName, rk.N.BitLen())
}
