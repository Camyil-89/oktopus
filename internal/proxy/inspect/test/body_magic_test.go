package inspect_test

import (
	"testing"

	"oktopus/internal/proxy/inspect"
)

func TestDetectBodyMagic(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   []byte
		want []string
	}{
		{[]byte("MZ\x90\x00"), []string{"pe"}},
		{[]byte{0x7f, 'E', 'L', 'F'}, []string{"elf"}},
		{[]byte("%PDF-1.4"), []string{"pdf"}},
		{[]byte{'P', 'K', 3, 4}, []string{"zip"}},
		{[]byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}, []string{"ole_compound"}},
	}
	for _, tc := range cases {
		got := inspect.DetectBodyMagic(tc.in)
		if len(got) != len(tc.want) {
			t.Fatalf("DetectBodyMagic(%q) = %v, want %v", tc.in, got, tc.want)
		}
		for i := range tc.want {
			if got[i] != tc.want[i] {
				t.Fatalf("DetectBodyMagic(%q) = %v, want %v", tc.in, got, tc.want)
			}
		}
	}
}