//nolint:goconst,funlen
package hexicao_test

import (
	"reflect"
	"testing"

	"github.com/pierow2k/hexicao/internal/hexicao"
)

func TestQuery(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		queryData hexicao.QueryData
		want      hexicao.QueryData
		wantErr   bool
	}{
		{
			name: "Valid N-Number",
			queryData: hexicao.QueryData{
				Query: "N83130",
			},
			want: hexicao.QueryData{
				Query:      "N83130",
				QueryType:  "N-Number",
				ICAOHex:    "ab5eeb",
				ICAOBinary: "101010110101111011101011",
				ICAOOctal:  "52657353",
				NNumber:    "N83130",
			},
			wantErr: false,
		},
		{
			name: "Valid lowercase ICAO hex",
			queryData: hexicao.QueryData{
				Query: "abafe1",
			},
			want: hexicao.QueryData{
				Query:      "abafe1",
				QueryType:  "ICAO",
				ICAOHex:    "abafe1",
				ICAOBinary: "101010111010111111100001",
				ICAOOctal:  "52727741",
				NNumber:    "N852MH",
			},
			wantErr: false,
		},
		{
			name: "Valid octal ICAO",
			queryData: hexicao.QueryData{
				Query: "52657353",
			},
			want: hexicao.QueryData{
				Query:      "52657353",
				QueryType:  "Octal",
				ICAOHex:    "ab5eeb",
				ICAOBinary: "101010110101111011101011",
				ICAOOctal:  "52657353",
				NNumber:    "N83130",
			},
			wantErr: false,
		},
		{
			name: "Valid binary ICAO",
			queryData: hexicao.QueryData{
				Query: "101010110101111011101011",
			},
			want: hexicao.QueryData{
				Query:      "101010110101111011101011",
				QueryType:  "Binary",
				ICAOHex:    "ab5eeb",
				ICAOBinary: "101010110101111011101011",
				ICAOOctal:  "52657353",
				NNumber:    "N83130",
			},
			wantErr: false,
		},
		{
			name: "Valid uppercase ICAO hex",
			queryData: hexicao.QueryData{
				Query: "A2405A",
			},
			want: hexicao.QueryData{
				Query:      "A2405A",
				QueryType:  "ICAO",
				ICAOHex:    "a2405a", // normalized to lowercase by resolveICAOHex
				ICAOBinary: "101000100100000001011010",
				ICAOOctal:  "50440132",
				NNumber:    "N244RH",
			},
			wantErr: false,
		},
		{
			name: "Valid non-US ICAO hex returns N/A for N-Number",
			queryData: hexicao.QueryData{
				Query: "c06539",
			},
			want: hexicao.QueryData{
				Query:      "c06539",
				QueryType:  "ICAO",
				ICAOHex:    "c06539",
				ICAOBinary: "110000000110010100111001",
				ICAOOctal:  "60062471",
				NNumber:    "N/A",
			},
			wantErr: false,
		},
		{
			name: "Empty query returns error",
			queryData: hexicao.QueryData{
				Query: "",
			},
			want:    hexicao.QueryData{},
			wantErr: true,
		},
		{
			name: "Unrecognized query format returns error",
			queryData: hexicao.QueryData{
				Query: "invalid-query",
			},
			want:    hexicao.QueryData{},
			wantErr: true,
		},
		{
			name: "Invalid binary returns error",
			queryData: hexicao.QueryData{
				Query: "101010110101111011101011000",
			},
			want:    hexicao.QueryData{},
			wantErr: true,
		},
		{
			name: "Invalid octal with correct octal length returns error",
			queryData: hexicao.QueryData{
				Query: "ABCDEFGH",
			},
			want:    hexicao.QueryData{},
			wantErr: true,
		},
		{
			name: "Invalid hex ICAO with correct hex ICAO length returns error",
			queryData: hexicao.QueryData{
				Query: "z1b2c3",
			},
			want:    hexicao.QueryData{},
			wantErr: true,
		},
		{
			name: "Invalid binary with correct binary length returns error",
			queryData: hexicao.QueryData{
				Query: "101ABC110101111011101011000",
			},
			want:    hexicao.QueryData{},
			wantErr: true,
		},
	}
	for _, testTable := range tests {
		t.Run(testTable.name, func(t *testing.T) {
			t.Parallel()

			got, gotErr := hexicao.Query(testTable.queryData)
			if gotErr != nil {
				if !testTable.wantErr {
					t.Errorf("Query() failed: %v", gotErr)
				}

				return
			}

			if testTable.wantErr {
				t.Fatal("Query() succeeded unexpectedly")
			}

			if !reflect.DeepEqual(got, testTable.want) {
				t.Errorf("Query() = %v, want %v", got, testTable.want)
			}
		})
	}
}
