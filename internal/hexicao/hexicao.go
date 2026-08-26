// Package hexicao converts an American aircraft's registration number
// (tail number or N-Number) to its six hexadecimal digit 24-bit ICAO
// identifier and vice versa.
package hexicao

const (
	charset  = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	digitset = "0123456789"
	hexset   = "0123456789ABCDEF"
	allchars = charset + digitset

	// Pre-calculated bucket sizes used for mapping ICAO addresses to
	// N-Numbers.
	suffixSize  = 1 + len(charset)*(1+len(charset))      // 601
	bucket4Size = 1 + len(charset) + len(digitset)       // 35
	bucket3Size = len(digitset)*bucket4Size + suffixSize // 951
	bucket2Size = len(digitset)*bucket3Size + suffixSize // 10111
	bucket1Size = len(digitset)*bucket2Size + suffixSize // 101711

	// HexICAOLength is the length of a hexadecimal ICAO identifier.
	HexICAOLength = 6
	// BinaryLength is the length of a binary ICAO identifier.
	BinaryLength = 24
	// OctalLength is the length of an octal ICAO identifier.
	OctalLength = 8
)
