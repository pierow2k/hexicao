// Package hexicao converts an American aircraft's registration number
// (tail number or N-Number) to its six hexadecimal digit 24-bit ICAO
// identifier and vice versa.
package hexicao

import (
	"errors"
	"fmt"
	"strings"
)

const (
	// NNumberMaxLength is the maximum length of a registration number.
	NNumberMaxLength = 6
	// SuffixMaxLen is the maximum number of alphabetical characters
	// allowed in an N-Number suffix (e.g., "AB" in N123AB).
	SuffixMaxLen = 2
)

var (
	// ErrInvalidNNumberLength is returned when an N-Number is empty or
	// exceeds NNumberMaxLength.
	ErrInvalidNNumberLength = errors.New("invalid N-Number length")
	// ErrInvalidNNumberPrefix is returned when an N-Number does not
	// start with 'N'.
	ErrInvalidNNumberPrefix = errors.New("N-Number must start with 'N'")
	// ErrInvalidNNumberCharacter is returned when an invalid character
	// is present anywhere in the N-Number.
	ErrInvalidNNumberCharacter = errors.New("invalid character in N-Number")
	// ErrInvalidNNumberAlphaPosition is returned when an alphabetical
	// character appears before the suffix of the N-Number.
	ErrInvalidNNumberAlphaPosition = errors.New("alpha characters must only be at the end")
	// ErrInvalidNNumberSuffix is returned when a non-alphabetical
	// character is present in the N-Number suffix.
	ErrInvalidNNumberSuffix = errors.New("invalid character in suffix")
	// ErrInvalidNNumberFirstDigit is returned when the first character
	// after 'N' is not a digit from 1 through 9.
	ErrInvalidNNumberFirstDigit = errors.New("first digit must be 1-9")
)

// suffixOffset computes the numeric offset corresponding to the given
// alphabetical suffix. It returns an error if the suffix contains
// invalid characters.
func suffixOffset(suffix string) (int, error) {
	if len(suffix) == 0 {
		return 0, nil
	}

	if len(suffix) > SuffixMaxLen {
		return 0, fmt.Errorf(
			"%w: length %d exceeds maximum %d",
			ErrInvalidNNumberSuffix,
			len(suffix),
			SuffixMaxLen,
		)
	}

	for _, c := range suffix {
		if !strings.ContainsRune(charset, c) {
			return 0, fmt.Errorf("%w: %c", ErrInvalidNNumberSuffix, c)
		}
	}

	idx0 := strings.IndexByte(charset, suffix[0])
	count := (len(charset)+1)*idx0 + 1

	if len(suffix) == SuffixMaxLen {
		idx1 := strings.IndexByte(charset, suffix[1])
		count += idx1 + 1
	}

	return count, nil
}

// createICAO creates an American ICAO number composed from the prefix ('a' for USA)
// and the given integer count.
func createICAO(prefix string, count int) (string, error) {
	suffix := fmt.Sprintf("%x", count)

	totalLength := len(prefix) + len(suffix)

	return prefix + strings.Repeat("0", HexICAOLength-totalLength) + suffix, nil
}

// validateNNumber checks the structural format of an N-Number. It
// verifies that the length is 2 to 6 characters, the prefix is 'N', the
// first digit is 1 through 9 (no leading zeros), all characters belong
// to the valid character set, and alphabetical characters appear only
// in the trailing suffix positions. It does not inspect suffix
// semantics; suffixOffset handles that separately.
func validateNNumber(nnumber string) error {
	// N-Numbers must be 2 to 6 characters inclusive (e.g., "N1" to "N99999").
	if len(nnumber) < 2 || len(nnumber) > NNumberMaxLength {
		return ErrInvalidNNumberLength
	}

	if nnumber[0] != 'N' {
		return ErrInvalidNNumberPrefix
	}

	// The first character after 'N' must be a digit 1-9 (no leading zeros).
	if nnumber[1] < '1' || nnumber[1] > '9' {
		return ErrInvalidNNumberFirstDigit
	}

	// Characters before the suffix zone must be digits; only the last
	// SuffixMaxLen positions may contain alphabetical characters.
	suffixZoneStart := len(nnumber) - SuffixMaxLen

	for index := 1; index < len(nnumber); index++ {
		c := rune(nnumber[index])
		if !strings.ContainsRune(allchars, c) {
			return fmt.Errorf("%w: %c", ErrInvalidNNumberCharacter, c)
		}

		if index < suffixZoneStart && strings.ContainsRune(charset, c) {
			return ErrInvalidNNumberAlphaPosition
		}
	}

	return nil
}

// digitBucket returns the count contribution for a digit at the given index
// within the stripped N-Number (i.e. after the leading 'N' is removed).
// Indices 0–3 are the four "middle" digit slots; any other index contributes 0.
//
//nolint:mnd
func digitBucket(index, digit int) int {
	switch index {
	case 0:
		return (digit - 1) * bucket1Size
	case 1:
		return digit*bucket2Size + suffixSize
	case 2:
		return digit*bucket3Size + suffixSize
	case 3:
		return digit*bucket4Size + suffixSize
	default:
		return 0
	}
}

// FromNNumber converts a Tail Number (N-Number) to the corresponding ICAO
// address.
func FromNNumber(nnumber string) (string, error) {
	nnumber = strings.ToUpper(nnumber)
	if err := validateNNumber(nnumber); err != nil {
		return "", err
	}

	// 'a' prefix designates the United States in the ICAO standard.
	prefix := "a"
	count := 0

	if len(nnumber) > 1 {
		nnumber = nnumber[1:] // strip the 'N'
		count++               // represent the 'N'

	Loop:
		for index := 0; index < len(nnumber); index++ {
			switch {
			case index == NNumberMaxLength-2: // index 4: last possible char
				count += strings.IndexByte(allchars, nnumber[index]) + 1

			case strings.ContainsRune(charset, rune(nnumber[index])):
				// First alphabetical char
				off, err := suffixOffset(nnumber[index:])
				if err != nil {
					return "", err
				}

				count += off

				break Loop // nothing comes after alphabetical chars

			default:
				// It's a number
				count += digitBucket(index, int(nnumber[index]-'0'))
			}
		}
	}

	return createICAO(prefix, count)
}
