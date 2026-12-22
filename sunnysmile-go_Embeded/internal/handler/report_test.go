package handler

import "testing"

func TestCSVCell(t *testing.T) {
	cases := map[string]string{
		"Aisyah":      "Aisyah",
		"=SUM(A1:A2)": "'=SUM(A1:A2)",
		"+62 812":     "'+62 812",
		"-test":       "'-test",
		"@cmd":        "'@cmd",
		"-":           "'-",
	}
	for in, want := range cases {
		if got := csvCell(in); got != want {
			t.Errorf("csvCell(%q) = %q, want %q", in, got, want)
		}
	}
}
