//nolint:goconst
package hexicao_test

import (
	"fmt"

	"github.com/pierow2k/hexicao/internal/hexicao"
)

func ExampleFromNNumber_example() {
	icao, err := hexicao.FromNNumber("N963NN")
	if err != nil {
		panic(err)
	}

	fmt.Println("ICAO:", icao)

	// Output:
	// ICAO: ad6884
}

func ExampleToNNumber() {
	nNumber, err := hexicao.ToNNumber("ad6884")
	if err != nil {
		panic(err)
	}

	fmt.Println("N-Number:", nNumber)

	// Output:
	// N-Number: N963NN
}

func ExampleHexToOctal() {
	hex := "ab5eeb"

	octal, err := hexicao.HexToOctal(hex)
	if err != nil {
		panic(err)
	}

	fmt.Printf("HEX: %s\n", hex)
	fmt.Printf("Octal: %s\n", octal)

	// Output:
	// HEX: ab5eeb
	// Octal: 52657353
}

func ExampleOctalToHex() {
	octal := "52657353"

	hex, err := hexicao.OctalToHex(octal)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Octal: %s\n", octal)
	fmt.Printf("HEX: %s\n", hex)

	// Output:
	// Octal: 52657353
	// HEX: ab5eeb
}

func ExampleHexToBinary() {
	hex := "ab5eeb"

	binary, err := hexicao.HexToBinary(hex)
	if err != nil {
		panic(err)
	}

	fmt.Printf("HEX: %s\n", hex)
	fmt.Printf("Binary: %s\n", binary)

	// Output:
	// HEX: ab5eeb
	// Binary: 101010110101111011101011
}

func ExampleBinaryToHex() {
	binary := "101010110101111011101011"

	hex, err := hexicao.BinaryToHex(binary)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Binary: %s\n", binary)
	fmt.Printf("HEX: %s\n", hex)

	// Output:
	// Binary: 101010110101111011101011
	// HEX: ab5eeb
}

func ExampleQuery() {
	var queryData hexicao.QueryData

	queryData.Query = "ab5eeb"

	result, err := hexicao.Query(queryData)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Query Type: %s\n", result.QueryType)
	fmt.Printf("ICAO Hex: %s\n", result.ICAOHex)
	fmt.Printf("ICAO Binary: %s\n", result.ICAOBinary)
	fmt.Printf("ICAO Octal: %s\n", result.ICAOOctal)
	fmt.Printf("N-Number: %s\n", result.NNumber)

	// Output:
	// Query Type: ICAO
	// ICAO Hex: ab5eeb
	// ICAO Binary: 101010110101111011101011
	// ICAO Octal: 52657353
	// N-Number: N83130
}
