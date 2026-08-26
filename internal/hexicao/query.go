package hexicao

import (
	"errors"
	"fmt"
	"strings"
)

// QueryData represents an aircraft query and its resolved ICAO address formats.
// To use it, populate the Query field with an N-Number (e.g., "N12345"),
// an ICAO hex code (e.g., "A1B2C3"), an octal string, or a binary string.
// Pass it to the Query function to populate the remaining fields.
type QueryData struct {
	// ICAOBinary is the 24-bit ICAO address represented as a binary string.
	ICAOBinary string `json:"icaoBinary"`
	// ICAOHex is the 24-bit ICAO address represented as a 6-character
	// hexadecimal string (e.g., "A1B2C3").
	ICAOHex string `json:"icaoHex"`
	// ICAOOctal is the 24-bit ICAO address represented as an octal string.
	ICAOOctal string `json:"icaoOctal"`
	// NNumber is the FAA registration (tail number) associated with the
	// ICAO address (e.g., "N12345").
	NNumber string `json:"nNumber"`
	// Query is the raw user input to be classified and resolved.
	Query string `json:"query"`
	// QueryType identifies the format of the Query field.
	// It is one of: "Octal", "Binary", "ICAO", or "N-Number".
	QueryType string `json:"queryType"`
}

// ErrUnrecognizedQuery is returned when the query type cannot be determined.
var ErrUnrecognizedQuery = errors.New("unrecognized query")

// resolveICAOHex classifies the query and populates QueryType and ICAOHex.
func resolveICAOHex(queryData QueryData) (QueryData, error) {
	if queryData.Query == "" {
		return QueryData{}, ErrUnrecognizedQuery
	}

	query := strings.ToLower(queryData.Query)
	firstCharacter := query[0]
	length := len(query)

	var err error

	switch {
	case length == OctalLength:
		queryData.QueryType = "Octal"
		queryData.ICAOHex, err = OctalToHex(query)
	case length == BinaryLength:
		queryData.QueryType = "Binary"
		queryData.ICAOHex, err = BinaryToHex(query)
	case firstCharacter == 'n':
		// Check for N-Number before ICAO hex, because an N-Number can also be
		// 6 characters long (e.g., "N12345").
		queryData.QueryType = "N-Number"
		queryData.ICAOHex, err = FromNNumber(query)
	case length == HexICAOLength:
		// Any 6-character string that isn't an N-Number is treated as an ICAO
		// hex code. Invalid hex characters will be caught by downstream
		// conversion functions.
		queryData.QueryType = "ICAO"
		queryData.ICAOHex = query
	default:
		return QueryData{}, ErrUnrecognizedQuery
	}

	if err != nil {
		return QueryData{}, fmt.Errorf("resolve %s query %q: %w", queryData.QueryType, query, err)
	}

	return queryData, nil
}

// Query resolves a query string into all supported ICAO address formats.
//
// The Query field of the provided QueryData must be set to a 24-bit ICAO
// address in hexadecimal, octal, or binary form, or an FAA N-Number. The
// input format is detected automatically and used to resolve the canonical
// hexadecimal address. The returned QueryData contains the address in
// binary, hexadecimal, and octal formats, the classified query type, and
// the associated N-Number.
//
// If the address is not registered with the FAA (i.e., outside the US
// N-Number range), NNumber is set to "N/A". If the query is empty or its
// format cannot be determined, Query returns an error wrapping
// ErrUnrecognizedQuery.
func Query(queryData QueryData) (QueryData, error) {
	var err error
	if queryData, err = resolveICAOHex(queryData); err != nil {
		return QueryData{}, err
	}

	if queryData.ICAOBinary, err = HexToBinary(queryData.ICAOHex); err != nil {
		return QueryData{}, fmt.Errorf("hex to binary: %w", err)
	}

	if queryData.ICAOOctal, err = HexToOctal(queryData.ICAOHex); err != nil {
		// Unreachable under normal conditions: HexToBinary just validated
		// this exact string. Kept as a defensive measure.
		return QueryData{}, fmt.Errorf("hex to octal: %w", err)
	}

	// Only US N-Numbers can be calculated, return N/A if the conversion fails.
	if queryData.NNumber, err = ToNNumber(queryData.ICAOHex); err != nil {
		queryData.NNumber = "N/A"
	}

	return queryData, nil
}
