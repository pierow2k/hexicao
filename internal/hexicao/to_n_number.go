// Package hexicao converts an American aircraft's registration number
// (tail number or N-Number) to its six hexadecimal digit 24-bit ICAO
// identifier and vice versa.
package hexicao

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	// ErrInvalidICAOCharacter is returned when an invalid character is
	// found in the ICAO identifier.
	ErrInvalidICAOCharacter = errors.New("invalid character in ICAO")

	// ErrInvalidICAOLength is returned when an ICAO address is not
	// exactly HexICAOLength characters long.
	ErrInvalidICAOLength = errors.New("invalid ICAO length")

	// ErrInvalidICAOPrefix is returned when an ICAO address does not
	// start with 'A', which is required for US-registered aircraft.
	ErrInvalidICAOPrefix = errors.New("ICAO must start with 'A'")
)

// getSuffix computes the letter-based suffix for an N-Number given a
// numeric offset within the suffix space.
//
// The suffix space is organized as follows:
//
//   - offset 0 yields an empty suffix (no trailing letters);
//   - offsets 1 through len(charset) yield a single-letter suffix;
//   - offsets len(charset)+1 and beyond yield a two-letter suffix,
//     where the first letter cycles through charset once per group of
//     len(charset)+1 values, and the second letter cycles through
//     charset within each group.
func getSuffix(offset int) string {
	if offset == 0 {
		return ""
	}

	// Determine the first (and possibly only) suffix letter. Each
	// group of len(charset)+1 offsets shares the same first letter:
	// the group's first slot is a standalone single-letter suffix,
	// and the remaining slots append a second letter.
	char0 := charset[(offset-1)/(len(charset)+1)]

	rem := (offset - 1) % (len(charset) + 1)
	if rem == 0 {
		// This offset corresponds to the single-letter suffix slot.
		return string(char0)
	}

	// The remainder selects the second letter from charset.
	return string(char0) + string(charset[rem-1])
}

// validateICAO checks the length, prefix, and character set of the
// provided ICAO address. It returns an error describing the first
// validation failure encountered, or nil if the address is valid.
func validateICAO(icao string) error {
	if len(icao) != HexICAOLength {
		return fmt.Errorf(
			"%w: must be exactly %d characters long",
			ErrInvalidICAOLength,
			HexICAOLength,
		)
	}

	if icao[0] != 'A' {
		return ErrInvalidICAOPrefix
	}

	for _, c := range icao {
		if !strings.ContainsRune(hexset, c) {
			return fmt.Errorf("%w: %c", ErrInvalidICAOCharacter, c)
		}
	}

	return nil
}

// ToNNumber converts a 6-character hexadecimal ICAO address to its
// associated American tail number (N-Number).
//
// The ICAO address must be in the range A00000 through AFFFFF, which
// the FAA assigns to US-registered aircraft. The address is
// case-insensitive and is normalized to uppercase before processing.
func ToNNumber(icao string) (string, error) {
	icao = strings.ToUpper(icao)

	if err := validateICAO(icao); err != nil {
		return "", err
	}

	output := "N"

	// Parse the remaining base-16 string (excluding the 'A' prefix)
	// into an integer representing the offset within the US ICAO
	// allocation.
	integer, err := strconv.ParseInt(icao[1:], 16, 64)
	if err != nil {
		// Defensive check; should not be reachable.
		return "", fmt.Errorf("failed to parse ICAO hex: %w", err)
	}

	// Adjust for the 'A' prefix offset: ICAO address A00000 maps to
	// the first N-Number, so subtract one to obtain a zero-based count.
	integer--

	if integer < 0 {
		// ICAO address A00000 maps to the bare "N" with no suffix.
		return output, nil
	}

	// Convert to int to match the bucket size variable types.
	count := int(integer)

	// Determine the first (required) digit of the N-Number, which
	// ranges from 1 to 9.
	dig1 := count/bucket1Size + 1
	rem1 := count % bucket1Size
	output += strconv.Itoa(dig1)

	// If the remainder falls within the suffix range, the N-Number
	// consists of only the first digit followed by a suffix.
	if rem1 < suffixSize {
		return output + getSuffix(rem1), nil
	}

	// Determine the second digit (0-9). Subtract suffixSize to skip
	// past the suffix range reserved after the first digit.
	rem1 -= suffixSize
	dig2 := rem1 / bucket2Size
	rem2 := rem1 % bucket2Size
	output += strconv.Itoa(dig2)

	if rem2 < suffixSize {
		return output + getSuffix(rem2), nil
	}

	// Determine the third digit (0-9).
	rem2 -= suffixSize
	dig3 := rem2 / bucket3Size
	rem3 := rem2 % bucket3Size
	output += strconv.Itoa(dig3)

	if rem3 < suffixSize {
		return output + getSuffix(rem3), nil
	}

	// Determine the fourth digit (0-9).
	rem3 -= suffixSize
	dig4 := rem3 / bucket4Size
	rem4 := rem3 % bucket4Size
	output += strconv.Itoa(dig4)

	// A remainder of zero means no trailing character follows the
	// fourth digit.
	if rem4 == 0 {
		return output, nil
	}

	// Map the remaining remainder to a single trailing character,
	// which may be a letter from charset or a digit from digitset.
	return output + string(allchars[rem4-1]), nil
}
