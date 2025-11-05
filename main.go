package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	inputFile   string
	outputFile  string
	concurrency int
)

func main() {
	// Initialize colors based on terminal detection
	InitColors()

	rootCmd := &cobra.Command{
		Use:   "kv-inject",
		Short: "Inject Azure Key Vault secrets into environment files",
		Long: `kv-inject reads an .env template file and resolves Azure Key Vault references
to actual secret values, writing the result to an output file.

Reference format: kv://<keyvault_name>.secret.<secret_name>[.<version_id>]

Use '-' for input/output to read from stdin or write to stdout for piping.`,
		RunE:          runInject,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCmd.Flags().StringVarP(&inputFile, "input", "i", ".env.template", "Input .env template file (use '-' for stdin)")
	rootCmd.Flags().StringVarP(&outputFile, "output", "o", ".env", "Output .env file (use '-' for stdout)")
	rootCmd.Flags().IntVar(&concurrency, "concurrency", 5, "Number of concurrent batches")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func runInject(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Determine if we're writing to stdout (suppress status messages if so)
	writingToStdout := outputFile == "-"

	// Parse input file
	lines, err := ParseEnvFile(inputFile)
	if err != nil {
		return fmt.Errorf("failed to parse input file: %w", err)
	}

	// Extract Key Vault references
	references := ExtractReferences(lines)
	if len(references) == 0 {
		if !writingToStdout {
			fmt.Println(Yellow("No Key Vault references found, copying file as-is"))
		}
		return WriteEnvFile(outputFile, lines)
	}

	if !writingToStdout {
		fmt.Printf("Found %d Key Vault references\n", len(references))
	}

	// Resolve secrets
	resolver, err := NewKeyVaultResolver(ctx)
	if err != nil {
		return fmt.Errorf("failed to initialize Azure client: %w", err)
	}

	results, err := resolver.ResolveSecrets(ctx, references, concurrency)
	if err != nil {
		return fmt.Errorf("failed to resolve secrets: %w", err)
	}

	// Report results
	successful := 0
	failed := 0
	for _, result := range results {
		if result.Error != nil {
			failed++
			fmt.Fprintf(os.Stderr, "%s Failed to resolve %s:\n  %v\n",
				BoldRed("✗"),
				Yellow(result.Reference.OriginalValue),
				Red(result.Error.Error()))
		} else {
			successful++
		}
	}

	if !writingToStdout {
		fmt.Printf("%s Successfully resolved: %s/%d secrets\n",
			BoldGreen("✓"),
			fmt.Sprintf("%d", successful),
			len(results))
	}
	if failed > 0 {
		if !writingToStdout {
			fmt.Printf("%s Failed: %s secrets\n",
				BoldRed("✗"),
				BoldRed(fmt.Sprintf("%d", failed)))
		}
		return fmt.Errorf("some secrets failed to resolve")
	}

	// Replace references with values
	if err := ReplaceReferences(lines, results); err != nil {
		return fmt.Errorf("failed to replace references: %w", err)
	}

	// Write output file
	if err := WriteEnvFile(outputFile, lines); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	if !writingToStdout {
		fmt.Printf("%s Output written to: %s\n", BoldGreen("✓"), BoldBlue(outputFile))
	}
	return nil
}
