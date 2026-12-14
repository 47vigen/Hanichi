package practice

import "testing"

func TestNormalizeCloze(t *testing.T) {
	tests := []struct{ input, want string }{
		{"  كاربرد\t  يونيكد \n ۱۲٣٤ ", "کاربرد یونیکد 1234"},
		{"Case\u00a0FOLD", "case fold"},
		{"می\u200cرود", "میرود"},
	}
	for _, tc := range tests {
		if got := NormalizeCloze(tc.input); got != tc.want {
			t.Errorf("NormalizeCloze(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
