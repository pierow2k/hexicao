// Package cmd implements the command-line interface for the icao application.
package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/pierow2k/hexicao/internal/hexicao"
	"github.com/spf13/cobra"
)

// ErrInvalidQuery is returned when the query string starts with an invalid
// character.
var ErrInvalidQuery = errors.New("query string must begin with 'N' or 'A'")

// Set temporary values for versioning. These are overwritten by linker flags
// in the Makefile at compile time.
var (
	BuildDate     = "YYYY-MM-DDTHH:MM:SS-0000"
	CopyrightDate = "2026"
	Version       = "v0.0.0-dev"
	License       = "Licensed under the MIT License <https://opensource.org/licenses/MIT>"
)

// rootCmd is the main command for the icao application.
// It represents the base command when called without any subcommands.
var rootCmd = &cobra.Command{
	Use:   "hexicao",
	Short: "hexicao converts ICAO identifier hex strings to N-Number and vice versa",
	Long: `hexicao is a command-line utility for converting between U.S. aircraft
registration numbers (N-Numbers) and their corresponding six-digit
hexadecimal 24-bit ICAO aircraft addresses.`,
	Example: `  # Convert N-Number to ICAO
  hexicao N108AE
  # Convert ICAO to N-Number
  hexicao a02271`,
	Version: fmt.Sprintf(
		"%s - built %s\nCopyright © %s Pierow2k\n%s",
		Version, BuildDate, CopyrightDate, License,
	),
	Args: cobra.ExactArgs(1), // Ensure exactly one argument is provided
	RunE: runFunction,
}

// Execute executes the root command and will exit with a non-zero status
// code if an error occurs. Execute adds any child commands to the root
// command automatically.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
}

// runFunction is the function that is executed when the root command is called.
func runFunction(_ *cobra.Command, args []string) error {
	var (
		err        error
		queryType  string
		result     string
		resultType string
	)

	query := strings.ToUpper(args[0])

	firstChar := string(query[0])

	switch firstChar {
	case "N":
		queryType = "N-Number"
		resultType = "ICAO"

		result, err = hexicao.FromNNumber(query)
		if err != nil {
			return fmt.Errorf("n-number lookup failed: %w", err)
		}
	case "A":
		queryType = "ICAO"
		resultType = "N-Number"

		result, err = hexicao.ToNNumber(query)
		if err != nil {
			return fmt.Errorf("ICAO hex lookup failed: %w", err)
		}
	default:
		return ErrInvalidQuery
	}

	fmt.Printf("%s: %s\n", queryType, query)
	fmt.Printf("%s: %s\n", resultType, result)

	return nil
}
