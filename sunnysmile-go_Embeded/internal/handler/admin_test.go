package handler

import "testing"

func TestConfirmMatchesUID(t *testing.T) {
	cases := []struct {
		input, uid string
		want       bool
	}{
		{"A1B2C3D4", "A1B2C3D4", true},
		{" a1b2c3d4 ", "A1B2C3D4", true},
		{"", "A1B2C3D4", false},
		{"A1B2C3D", "A1B2C3D4", false},
		{"A1B2C3D4X", "A1B2C3D4", false},
		{"nama staf", "A1B2C3D4", false},
	}
	for _, c := range cases {
		if got := confirmMatchesUID(c.input, c.uid); got != c.want {
			t.Errorf("confirmMatchesUID(%q,%q) = %v, want %v", c.input, c.uid, got, c.want)
		}
	}
}
