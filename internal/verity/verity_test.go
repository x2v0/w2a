package verity

import (
	"crypto/sha256"
	"os"
	"testing"
)

// TestComputeVerityTree_Empty — empty input must error (fs-verity requires at least 1 chunk).
func TestComputeVerityTree_Empty(t *testing.T) {
	_, _, err := ComputeVerityTree(nil)
	if err == nil {
		t.Fatal("expected error for empty input")
	}
}

// TestComputeVerityTree_Small — 1000 bytes (1 chunk, padded to 4K).
// rootHash = SHA256(padded 4K block with 1000 data bytes + 3096 zero bytes)
func TestComputeVerityTree_Small(t *testing.T) {
	data := make([]byte, 1000)
	for i := range data {
		data[i] = byte(i)
	}
	tree, root, err := ComputeVerityTree(data)
	if err != nil {
		t.Fatal(err)
	}
	// 1 chunk * 32 bytes = 32, padded to 4096 → 4096 tree.
	if len(tree) != 4096 {
		t.Fatalf("tree size: got %d, want 4096", len(tree))
	}
	if len(root) != 32 {
		t.Fatalf("root size: got %d, want 32", len(root))
	}
	// root = SHA256(tree[0:4096])
	expected := sha256.Sum256(tree)
	if string(root) != string(expected[:]) {
		t.Fatalf("root mismatch: got %x, want %x", root, expected)
	}
}

// TestComputeVerityTree_10K — 10000 bytes → 3 chunks → level 1.
func TestComputeVerityTree_10K(t *testing.T) {
	data := make([]byte, 10000)
	for i := range data {
		data[i] = byte(i)
	}
	tree, root, err := ComputeVerityTree(data)
	if err != nil {
		t.Fatal(err)
	}
	// 3 chunks * 32 = 96, padded to 4096. 96 <= 4096 → 1 level (4096).
	// (AOSP calculateLevelOffset: break when chunkCount*digestSize <= 4K.)
	if len(tree) != 4096 {
		t.Fatalf("tree size: got %d, want 4096", len(tree))
	}
	if len(root) != 32 {
		t.Fatalf("root size: got %d, want 32", len(root))
	}
	expected := sha256.Sum256(tree[0:4096])
	if string(root) != string(expected[:]) {
		t.Fatalf("root mismatch: got %x, want %x", root, expected)
	}
}

// TestComputeVerityTree_APK — real APK (if available), root must be 32 bytes.
func TestComputeVerityTree_APK(t *testing.T) {
	path := os.ExpandEnv("$HOME/tmp/wta-v3-debug.apk")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("APK not found at %s: %v", path, err)
	}
	_, root, err := ComputeVerityTree(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(root) != 32 {
		t.Fatalf("root size: got %d, want 32", len(root))
	}
	t.Logf("APK %d bytes, verity root %x", len(data), root)
}
