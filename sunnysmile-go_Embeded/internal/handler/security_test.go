package handler

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestValidateNewPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("OldPassword123"), 4)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		next    string
		confirm string
		wantErr bool
	}{
		{"terlalu pendek", "pendek", "pendek", true},
		{"konfirmasi beda", "PasswordBaru123", "PasswordBaru456", true},
		{"sama dengan lama", "OldPassword123", "OldPassword123", true},
		{"valid", "PasswordBaru123", "PasswordBaru123", false},
	}
	for _, c := range cases {
		msg := validateNewPassword(c.next, c.confirm, string(hash))
		if (msg != "") != c.wantErr {
			t.Errorf("%s: msg=%q, wantErr=%v", c.name, msg, c.wantErr)
		}
	}
}
