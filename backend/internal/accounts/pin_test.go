package accounts

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestValidPIN(t *testing.T) {
	for _, pin := range []string{"123456", "000000", "987654"} {
		if !ValidPIN(pin) {
			t.Errorf("ValidPIN(%q) = false, want true", pin)
		}
	}
	invalid := []string{
		"", "123", "1234", "12345", "1234567", "12345a", "12 345", " 123456", "123456 ", "123456\n", "-12345", "+12345",
		"١٢٣٤٥٦", // Arabic-Indic digits
		"１２３４５６", // full-width digits
	}
	for _, pin := range invalid {
		if ValidPIN(pin) {
			t.Errorf("ValidPIN(%q) = true, want false", pin)
		}
	}
}

func TestValidPassword(t *testing.T) {
	for _, pw := range []string{"rahasia1", "12345678", strings.Repeat("a", 72)} {
		if !ValidPassword(pw) {
			t.Errorf("ValidPassword(%q) = false, want true", pw)
		}
	}
	for _, pw := range []string{"", "   ", "        ", "1234567", strings.Repeat("a", 73)} {
		if ValidPassword(pw) {
			t.Errorf("ValidPassword(%q) = true, want false", pw)
		}
	}
}

func TestHashPIN(t *testing.T) {
	h, err := Input{}.HashPIN()
	if h != nil || err != nil {
		t.Fatalf("empty PIN: got %v, %v; want nil, nil", h, err)
	}
	h, err = Input{RecoveryPIN: "432109"}.HashPIN()
	if err != nil || h == nil {
		t.Fatalf("valid PIN: got %v, %v", h, err)
	}
	if *h == "432109" || strings.Contains(*h, "432109") {
		t.Fatal("PIN stored without hashing")
	}
	if bcrypt.CompareHashAndPassword([]byte(*h), []byte("432109")) != nil {
		t.Fatal("hash does not match original PIN")
	}
	if bcrypt.CompareHashAndPassword([]byte(*h), []byte("123456")) == nil {
		t.Fatal("hash matches a different PIN")
	}
	if _, err := (Input{RecoveryPIN: "1234"}).HashPIN(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("4-digit PIN: got %v, want ErrInvalid", err)
	}
}

func TestInputHashRejectsInvalidPIN(t *testing.T) {
	in := Input{Username: "kasir", DisplayName: "Kasir", Role: "CASHIER", Password: "rahasia123", RecoveryPIN: "1234"}
	if _, err := in.Hash(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("short PIN: got %v, want ErrInvalid", err)
	}
	in.RecoveryPIN = ""
	if _, err := in.Hash(); err != nil {
		t.Fatalf("account without PIN must stay valid: %v", err)
	}
}

// Invalid input must be rejected before any database access, so a nil pool is safe here.
func TestResetWithPINValidatesBeforeDatabase(t *testing.T) {
	cases := []struct{ name, username, pin, password string }{
		{"empty username", "", "432109", "SandiBaru1"},
		{"blank username", "   ", "432109", "SandiBaru1"},
		{"username too long", strings.Repeat("a", 81), "432109", "SandiBaru1"},
		{"username with NUL", "kas\x00ir", "432109", "SandiBaru1"},
		{"short PIN", "kasir", "1234", "SandiBaru1"},
		{"non-digit PIN", "kasir", "12345a", "SandiBaru1"},
		{"long PIN", "kasir", "1234567", "SandiBaru1"},
		{"empty password", "kasir", "432109", ""},
		{"short password", "kasir", "432109", "1234567"},
		{"blank password", "kasir", "432109", "        "},
		{"password over 72 bytes", "kasir", "432109", strings.Repeat("a", 73)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ResetWithPIN(t.Context(), nil, nil, c.username, c.pin, c.password)
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("got %v, want ErrInvalid", err)
			}
		})
	}
}
