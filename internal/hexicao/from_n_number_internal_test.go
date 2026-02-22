//nolint:funlen
package hexicao

import (
	"testing"
)

func TestDigitBucket(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		index int
		digit int
		want  int
	}{
		{
			name:  "Index 0 (first digit)",
			index: 0,
			digit: 1,
			want:  0, // (1-1) * bucket1Size
		},
		{
			name:  "Index 1 (second digit)",
			index: 1,
			digit: 2,
			want:  2*bucket2Size + suffixSize,
		},
		{
			name:  "Index 2 (third digit)",
			index: 2,
			digit: 3,
			want:  3*bucket3Size + suffixSize,
		},
		{
			name:  "Index 3 (fourth digit)",
			index: 3,
			digit: 4,
			want:  4*bucket4Size + suffixSize,
		},
		{
			name:  "Default case (unreachable in production)",
			index: 4,
			digit: 5,
			want:  0,
		},
	}
	for _, testTable := range tests {
		t.Run(testTable.name, func(t *testing.T) {
			t.Parallel()

			got := digitBucket(testTable.index, testTable.digit)
			if got != testTable.want {
				t.Errorf("digitBucket() = %v, want %v", got, testTable.want)
			}
		})
	}
}

func TestSuffixOffset(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		suffix  string
		want    int
		wantErr bool
	}{
		{
			name:   "empty suffix",
			suffix: "",
			want:   0,
		},
		{
			name:   "first single-letter suffix",
			suffix: "A",
			want:   1,
		},
		{
			name:   "second single-letter suffix",
			suffix: "B",
			want:   26,
		},
		{
			name:   "last single-letter suffix",
			suffix: "Z",
			want:   576,
		},
		{
			name:   "first two-letter suffix",
			suffix: "AA",
			want:   2,
		},
		{
			name:   "two-letter suffix",
			suffix: "AB",
			want:   3,
		},
		{
			name:   "last second character",
			suffix: "AZ",
			want:   25,
		},
		{
			name:   "second first character",
			suffix: "BA",
			want:   27,
		},
		{
			name:   "last two-letter suffix",
			suffix: "ZZ",
			want:   600,
		},
		{
			name:    "excluded letter I",
			suffix:  "I",
			wantErr: true,
		},
		{
			name:    "excluded letter O",
			suffix:  "O",
			wantErr: true,
		},
		{
			name:    "digit",
			suffix:  "A1",
			wantErr: true,
		},
		{
			name:    "lowercase letter",
			suffix:  "a",
			wantErr: true,
		},
		{
			name:    "suffix exceeds maximum length",
			suffix:  "AAA",
			wantErr: true,
		},
	}

	for _, testTable := range tests {
		t.Run(testTable.name, func(t *testing.T) {
			t.Parallel()

			got, gotErr := suffixOffset(testTable.suffix)
			if gotErr != nil {
				if !testTable.wantErr {
					t.Errorf("suffixOffset() failed: %v", gotErr)
				}

				return
			}

			if testTable.wantErr {
				t.Fatal("suffixOffset() succeeded unexpectedly")
			}

			if got != testTable.want {
				t.Errorf("suffixOffset() = %v, want %v", got, testTable.want)
			}
		})
	}
}
