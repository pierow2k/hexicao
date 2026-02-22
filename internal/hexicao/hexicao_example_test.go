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
