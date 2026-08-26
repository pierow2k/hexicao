//nolint:funlen
package hexicao_test

import (
	"testing"

	"github.com/pierow2k/hexicao/internal/hexicao"
)

func TestHexToOctal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		hex     string
		want    string
		wantErr bool
	}{
		{
			name:    "Empty string",
			hex:     "",
			want:    "",
			wantErr: true,
		},
		{
			name:    "Too short",
			hex:     "12345",
			want:    "",
			wantErr: true,
		},
		{
			name:    "Too long",
			hex:     "1234567",
			want:    "",
			wantErr: true,
		},
		{
			name:    "Invalid hex characters",
			hex:     "12345g",
			want:    "",
			wantErr: true,
		},
		{
			name: "Valid lower case all zeros",
			hex:  "000000",
			want: "00000000",
		},
		{
			name: "Valid lower case one",
			hex:  "000001",
			want: "00000001",
		},
		{
			name: "Valid lower case eight",
			hex:  "000008",
			want: "00000010",
		},
		{
			name: "Valid upper case max value",
			hex:  "FFFFFF",
			want: "77777777",
		},
		{
			name: "Valid mixed case",
			hex:  "AbCdEf",
			want: "52746757",
		},
	}
	for _, testTable := range tests {
		t.Run(testTable.name, func(t *testing.T) {
			t.Parallel()

			got, gotErr := hexicao.HexToOctal(testTable.hex)
			if gotErr != nil {
				if !testTable.wantErr {
					t.Errorf("HexToOctal() failed: %v", gotErr)
				}

				return
			}

			if testTable.wantErr {
				t.Fatal("HexToOctal() succeeded unexpectedly")
			}

			if got != testTable.want {
				t.Errorf("HexToOctal() = %v, want %v", got, testTable.want)
			}
		})
	}
}

func TestOctalToHex(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		octal   string
		want    string
		wantErr bool
	}{
		{
			name:  "all zeros",
			octal: "00000000",
			want:  "000000",
		},
		{
			name:  "one",
			octal: "00000001",
			want:  "000001",
		},
		{
			name:  "octal 10 to hex 8",
			octal: "00000010",
			want:  "000008",
		},
		{
			name:  "octal 100 to hex 40",
			octal: "00000100",
			want:  "000040",
		},
		{
			name:  "octal 1000 to hex 200",
			octal: "00001000",
			want:  "000200",
		},
		{
			name:  "random valid octal",
			octal: "12345670",
			want:  "29cbb8",
		},
		{
			name:  "max value 24-bit",
			octal: "77777777",
			want:  "ffffff",
		},
		{
			name:    "too short",
			octal:   "1234567",
			wantErr: true,
		},
		{
			name:    "too long",
			octal:   "123456700",
			wantErr: true,
		},
		{
			name:    "invalid octal digit (8)",
			octal:   "12345678",
			wantErr: true,
		},
		{
			name:    "invalid octal letter",
			octal:   "0000000G",
			wantErr: true,
		},
	}
	for _, testTable := range tests {
		t.Run(testTable.name, func(t *testing.T) {
			t.Parallel()

			got, gotErr := hexicao.OctalToHex(testTable.octal)
			if gotErr != nil {
				if !testTable.wantErr {
					t.Errorf("OctalToHex() failed: %v", gotErr)
				}

				return
			}

			if testTable.wantErr {
				t.Fatal("OctalToHex() succeeded unexpectedly")
			}

			if got != testTable.want {
				t.Errorf("OctalToHex() = %v, want %v", got, testTable.want)
			}
		})
	}
}

func TestHexToBinary(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		hex     string
		want    string
		wantErr bool
	}{
		{
			name: "valid lowercase prefix",
			hex:  "a00000",
			want: "101000000000000000000000",
		},
		{
			name: "valid lowercase mix",
			hex:  "a1b2c3",
			want: "101000011011001011000011",
		},
		{
			name: "valid uppercase max value",
			hex:  "FFFFFF",
			want: "111111111111111111111111",
		},
		{
			name: "valid zeros",
			hex:  "000000",
			want: "000000000000000000000000",
		},
		{
			name: "valid mixed case",
			hex:  "AbCdEf",
			want: "101010111100110111101111",
		},
		{
			name:    "invalid length too short",
			hex:     "00000",
			wantErr: true,
		},
		{
			name:    "invalid length too long",
			hex:     "0000000",
			wantErr: true,
		},
		{
			name:    "invalid hex character",
			hex:     "G00000",
			wantErr: true,
		},
		{
			name:    "empty string",
			hex:     "",
			wantErr: true,
		},
	}
	for _, testTable := range tests {
		t.Run(testTable.name, func(t *testing.T) {
			t.Parallel()

			got, gotErr := hexicao.HexToBinary(testTable.hex)
			if gotErr != nil {
				if !testTable.wantErr {
					t.Errorf("HexToBinary() failed: %v", gotErr)
				}

				return
			}

			if testTable.wantErr {
				t.Fatal("HexToBinary() succeeded unexpectedly")
			}

			if got != testTable.want {
				t.Errorf("HexToBinary() = %v, want %v", got, testTable.want)
			}
		})
	}
}

func TestBinaryToHex(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		binary  string
		want    string
		wantErr bool
	}{
		{
			name:   "all zeros",
			binary: "000000000000000000000000",
			want:   "000000",
		},
		{
			name:   "all ones (max value)",
			binary: "111111111111111111111111",
			want:   "ffffff",
		},
		{
			name:   "mixed value a1b2c3",
			binary: "101000011011001011000011",
			want:   "a1b2c3",
		},
		{
			name:   "mixed value 123456",
			binary: "000100100011010001010110",
			want:   "123456",
		},
		{
			name:    "invalid length (too short)",
			binary:  "101",
			wantErr: true,
		},
		{
			name:    "invalid length (too long)",
			binary:  "1111111111111111111111111",
			wantErr: true,
		},
		{
			name:    "invalid characters",
			binary:  "00000000000000000000000x",
			wantErr: true,
		},
		{
			name:    "empty string",
			binary:  "",
			wantErr: true,
		},
	}
	for _, testTable := range tests {
		t.Run(testTable.name, func(t *testing.T) {
			t.Parallel()

			got, gotErr := hexicao.BinaryToHex(testTable.binary)
			if gotErr != nil {
				if !testTable.wantErr {
					t.Errorf("BinaryToHex() failed: %v", gotErr)
				}

				return
			}

			if testTable.wantErr {
				t.Fatal("BinaryToHex() succeeded unexpectedly")
			}

			if got != testTable.want {
				t.Errorf("BinaryToHex() = %v, want %v", got, testTable.want)
			}
		})
	}
}
