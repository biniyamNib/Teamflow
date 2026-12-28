package services

import "testing"

func TestHashRefreshToken(t *testing.T) {
	token := "example-refresh-token"
	first := HashRefreshToken(token)
	if first != HashRefreshToken(token) {
		t.Fatal("hash should be deterministic")
	}
	if first == token {
		t.Fatal("hash must not equal the raw token")
	}
	if len(first) != 64 {
		t.Fatalf("expected 64-character SHA-256 hex digest, got %d", len(first))
	}
	if first == HashRefreshToken("different-token") {
		t.Fatal("different tokens should produce different hashes")
	}
}
