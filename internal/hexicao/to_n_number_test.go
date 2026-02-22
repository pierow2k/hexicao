//nolint:funlen
package hexicao_test

import (
	"testing"

	"github.com/pierow2k/hexicao/internal/hexicao"
)

func TestToNNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		icao    string
		want    string
		wantErr bool
	}{
		// --- Edge case: A00000 maps to bare "N" (integer becomes -1). ---
		{name: "A00000_bare_N", icao: "A00000", want: "N"},

		// --- One-digit N-Numbers (dig1 = 1) with suffixes ---

		// Suffix offset 0 → empty suffix.
		{name: "A00001_N1", icao: "A00001", want: "N1"},
		// Suffix offset 2 → first two-letter suffix "AA".
		{name: "A00002_N1AA", icao: "A00002", want: "N1A"},
		// Suffix offset 25 → last two-letter suffix starting with "A": "AZ".
		{name: "A0001A_N1AZ", icao: "A0001A", want: "N1AZ"},
		// Suffix offset 26 → first single-letter suffix in next group: "B".
		{name: "A0001B_N1B", icao: "A0001B", want: "N1B"},
		// Suffix offset 576 → last single-letter suffix: "Z".
		{name: "A00241_N1Z", icao: "A00241", want: "N1Z"},
		// Suffix offset 600 → last suffix overall: "ZZ".
		{name: "A00259_N1ZZ", icao: "A00259", want: "N1ZZ"},

		// --- Two-digit N-Numbers (dig1 = 1, dig2 = 0) ---

		// Transition point: rem1 == suffixSize, so we enter the two-digit
		// branch with dig2 = 0 and an empty suffix.
		{name: "A0025A_N10", icao: "A0025A", want: "N10"},
		// Two-digit N-Number with a single-letter suffix.
		{name: "A0025B_N10A", icao: "A0025B", want: "N10A"},

		// --- Three-digit N-Number (dig1 = 1, dig2 = 0, dig3 = 0) ---
		{name: "A004B3_N100", icao: "A004B3", want: "N100"},

		// --- Four-digit N-Numbers (dig4 branch) ---

		// rem4 == 0: no trailing character after four digits.
		{name: "A0070C_N1000", icao: "A0070C", want: "N1000"},
		// rem4 = 1: trailing letter from charset ('A').
		{name: "A0070D_N1000A", icao: "A0070D", want: "N1000A"},
		// rem4 = 25: trailing digit from digitset ('0'), forming five digits.
		{name: "A00725_N10000", icao: "A00725", want: "N10000"},

		// --- Different first-digit groups ---

		// dig1 = 2: second first-digit group.
		{name: "A18D50_N2", icao: "A18D50", want: "N2"},
		// dig1 = 9 with last suffix "ZZ": boundary of the N9 group.
		{name: "AC6CD1_N9ZZ", icao: "AC6CD1", want: "N9ZZ"},

		// --- Multi-digit N-Number ---
		// N2510: exercises dig1=2, dig2=5, dig3=1, dig4=0, rem4=0.
		{name: "A25D8D_N2510", icao: "A25D8D", want: "N2510"},

		// --- Case insensitivity ---

		// All-lowercase input is normalized to uppercase.
		{name: "a00001_lowercase", icao: "a00001", want: "N1"},
		// Mixed-case input (prefix already uppercase, tail lowercase).
		{name: "A0000a_mixed_case", icao: "A0000a", want: "N1AH"},

		// --- Error cases ---

		// Empty string fails length validation.
		{name: "empty_string", icao: "", wantErr: true},
		// Seven characters fails length validation.
		{name: "too_long", icao: "A000001", wantErr: true},
		// Five characters fails length validation.
		{name: "too_short", icao: "A0000", wantErr: true},
		// Does not start with 'A'.
		{name: "wrong_prefix", icao: "B00000", wantErr: true},
		// Contains 'G', which is not a valid hexadecimal character.
		{name: "invalid_hex_char", icao: "A0000G", wantErr: true},
	}

	for _, testTable := range tests {
		t.Run(testTable.name, func(t *testing.T) {
			t.Parallel()

			got, gotErr := hexicao.ToNNumber(testTable.icao)
			if gotErr != nil {
				if !testTable.wantErr {
					t.Errorf("ToNNumber(%q) returned unexpected error: %v", testTable.icao, gotErr)
				}

				return
			}

			if testTable.wantErr {
				t.Fatalf("ToNNumber(%q) succeeded unexpectedly; got %q", testTable.icao, got)
			}

			if got != testTable.want {
				t.Errorf("ToNNumber(%q) = %q, want %q", testTable.icao, got, testTable.want)
			}
		})
	}
}
