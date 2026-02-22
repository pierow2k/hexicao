//nolint:funlen
package hexicao_test

import (
	"testing"

	"github.com/pierow2k/hexicao/internal/hexicao"
)

func TestFromNNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		nnumber string
		want    string
		wantErr bool
	}{
		{
			name:    "Valid N-Number with full suffix",
			nnumber: "N963NN",
			want:    "ad6884",
			wantErr: false,
		},
		{
			name:    "Valid N-Number with just N and one digit",
			nnumber: "N1",
			want:    "a00001",
			wantErr: false,
		},
		{
			name:    "Valid N-Number with one digit and one suffix char",
			nnumber: "N1A",
			want:    "a00002",
			wantErr: false,
		},
		{
			name:    "Valid N-Number with one digit and two suffix chars",
			nnumber: "N3YZ",
			want:    "a31cde",
			wantErr: false,
		},
		{
			name:    "Valid N-Number with exactly four digits before the suffix",
			nnumber: "N1234A",
			want:    "a061bc",
			wantErr: false,
		},
		{
			name:    "Empty string",
			nnumber: "",
			want:    "",
			wantErr: true,
		},
		{
			name:    "Too long",
			nnumber: "N123456",
			want:    "",
			wantErr: true,
		},
		{
			name:    "Invalid prefix",
			nnumber: "A123",
			want:    "",
			wantErr: true,
		},
		{
			name:    "Invalid character",
			nnumber: "N12-34",
			want:    "",
			wantErr: true,
		},
		{
			name:    "Invalid alpha position",
			nnumber: "N1A2",
			want:    "",
			wantErr: true,
		},
		{
			name:    "Invalid suffix (digit after alpha)",
			nnumber: "N123A1",
			want:    "",
			wantErr: true,
		},
		{
			name:    "Invalid second digit (must be 1-9)",
			nnumber: "N01234",
			want:    "",
			wantErr: true,
		},
		{
			name:    "Invalid alpha position (alpha before the suffix)",
			nnumber: "N12Z34",
			want:    "",
			wantErr: true,
		},
	}
	for _, testTable := range tests {
		t.Run(testTable.name, func(t *testing.T) {
			t.Parallel()

			got, gotErr := hexicao.FromNNumber(testTable.nnumber)
			if gotErr != nil {
				if !testTable.wantErr {
					t.Errorf("FromNNumber() failed: %v", gotErr)
				}

				return
			}

			if testTable.wantErr {
				t.Fatal("FromNNumber() succeeded unexpectedly")
			}

			if got != testTable.want {
				t.Errorf("FromNNumber() = %v, want %v", got, testTable.want)
			}
		})
	}
}
