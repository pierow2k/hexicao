package hexicao

import (
	"errors"
	"fmt"
	"strconv"
)

var (
	// ErrInvalidICAOHex is returned when an ICAO hex identifier is not a valid
	// 6-character hexadecimal string.
	ErrInvalidICAOHex = errors.New("invalid ICAO hex identifier")
	// ErrICAOSizeExceeded is returned when the generated ICAO count exceeds the allowed hex length.
	// (Note: this was referenced in createICAO but missing from the original declarations).
	ErrICAOSizeExceeded = errors.New("ICAO size exceeded")
	// ErrInvalidICAOOctal is returned when an ICAO octal identifier is not a valid
	// 8-character octal string.
	ErrInvalidICAOOctal = errors.New("invalid ICAO octal identifier")
	// ErrInvalidICAOBinary is returned when an ICAO binary identifier is not a valid
	// 24-character binary string.
	ErrInvalidICAOBinary = errors.New("invalid ICAO binary identifier")
)

// HexToOctal converts a 6-digit hexadecimal ICAO identifier (such as the one
// returned by FromNNumber) into its 8-digit octal equivalent.
func HexToOctal(hex string) (string, error) {
	if len(hex) != HexICAOLength {
		return "", fmt.Errorf("%w: expected %d characters, got %d", ErrInvalidICAOHex, HexICAOLength, len(hex))
	}

	val, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return "", fmt.Errorf("%w: %q is not valid hexadecimal", ErrInvalidICAOHex, hex)
	}

	// 6 hex digits (24 bits) map exactly to an 8-digit octal representation.
	return fmt.Sprintf("%08o", val), nil
}

// OctalToHex converts an 8-digit octal ICAO identifier into its 6-digit
// hexadecimal equivalent.
func OctalToHex(octal string) (string, error) {
	if len(octal) != OctalLength {
		return "", fmt.Errorf("%w: expected 8 characters, got %d", ErrInvalidICAOOctal, len(octal))
	}

	val, err := strconv.ParseUint(octal, 8, 32)
	if err != nil {
		return "", fmt.Errorf("%w: %q is not valid octal", ErrInvalidICAOOctal, octal)
	}

	// 8 octal digits (24 bits) map exactly to a 6-digit hex representation.
	return fmt.Sprintf("%06x", val), nil
}

// HexToBinary converts a 6-digit hexadecimal ICAO identifier into its
// 24-digit binary equivalent.
func HexToBinary(hex string) (string, error) {
	if len(hex) != HexICAOLength {
		return "", fmt.Errorf("%w: expected %d characters, got %d", ErrInvalidICAOHex, HexICAOLength, len(hex))
	}

	val, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return "", fmt.Errorf("%w: %q is not valid hexadecimal", ErrInvalidICAOHex, hex)
	}

	// 6 hex digits (24 bits) map exactly to a 24-digit binary representation.
	return fmt.Sprintf("%024b", val), nil
}

// BinaryToHex converts a 24-digit binary ICAO identifier into its
// 6-digit hexadecimal equivalent.
func BinaryToHex(binary string) (string, error) {
	if len(binary) != BinaryLength {
		return "", fmt.Errorf("%w: expected 24 characters, got %d", ErrInvalidICAOBinary, len(binary))
	}

	val, err := strconv.ParseUint(binary, 2, 32)
	if err != nil {
		return "", fmt.Errorf("%w: %q is not valid binary", ErrInvalidICAOBinary, binary)
	}

	// 24 binary digits map exactly to a 6-digit hex representation.
	return fmt.Sprintf("%06x", val), nil
}
