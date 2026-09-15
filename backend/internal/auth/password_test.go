package auth

import (
	"strings"
	"testing"
)

func testHasher() *Hasher {
	// Lower cost than production so the test suite stays fast while still
	// exercising the real argon2id code path.
	return NewHasher(Argon2Params{Memory: 8 * 1024, Iterations: 1, Parallelism: 1})
}

func TestHasher_HashVerify(t *testing.T) {
	h := testHasher()

	tests := []struct {
		name     string
		password string
	}{
		{name: "typical password", password: "correct horse battery staple"},
		{name: "unicode password", password: "pȧsswörd-๙๙-🔒"},
		{name: "long password", password: strings.Repeat("a", 128)},
		{name: "single char", password: "x"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := h.Hash(tt.password)
			if err != nil {
				t.Fatalf("Hash() error = %v", err)
			}
			if !strings.HasPrefix(encoded, "$argon2id$") {
				t.Fatalf("encoded hash has unexpected format: %q", encoded)
			}

			ok, err := h.Verify(tt.password, encoded)
			if err != nil {
				t.Fatalf("Verify() error = %v", err)
			}
			if !ok {
				t.Fatal("Verify() = false for the correct password, want true")
			}

			ok, err = h.Verify(tt.password+"x", encoded)
			if err != nil {
				t.Fatalf("Verify() error on wrong password = %v", err)
			}
			if ok {
				t.Fatal("Verify() = true for a wrong password, want false")
			}
		})
	}
}

func TestHasher_HashUniqueSalt(t *testing.T) {
	h := testHasher()
	a, err := h.Hash("same-password")
	if err != nil {
		t.Fatal(err)
	}
	b, err := h.Hash("same-password")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("two hashes of the same password are identical; salt is not random")
	}
}

func TestHasher_VerifyAcrossParams(t *testing.T) {
	// A hash produced under one cost must still verify with a hasher configured
	// differently, because the parameters are read from the encoded hash itself.
	producer := NewHasher(Argon2Params{Memory: 16 * 1024, Iterations: 2, Parallelism: 1})
	encoded, err := producer.Hash("portable")
	if err != nil {
		t.Fatal(err)
	}
	verifier := NewHasher(Argon2Params{Memory: 8 * 1024, Iterations: 1, Parallelism: 1})
	ok, err := verifier.Verify("portable", encoded)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if !ok {
		t.Fatal("cross-parameter Verify() = false, want true")
	}
}

func TestHasher_VerifyMalformed(t *testing.T) {
	h := testHasher()
	good, err := h.Hash("pw")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		encoded string
		wantErr bool
	}{
		{name: "empty", encoded: "", wantErr: true},
		{name: "not phc", encoded: "plaintext", wantErr: true},
		{name: "wrong algorithm", encoded: "$argon2i$v=19$m=8,t=1,p=1$YWJj$YWJj", wantErr: true},
		{name: "too few fields", encoded: "$argon2id$v=19$m=8,t=1,p=1$YWJj", wantErr: true},
		{name: "bad version", encoded: "$argon2id$v=99$m=8,t=1,p=1$YWJj$YWJj", wantErr: true},
		{name: "bad base64 salt", encoded: "$argon2id$v=19$m=8,t=1,p=1$!!!$YWJj", wantErr: true},
		{name: "valid hash", encoded: good, wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := h.Verify("pw", tt.encoded)
			if tt.wantErr && err == nil {
				t.Fatal("expected an error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
