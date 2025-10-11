package main

import (
	"fmt"
	"os"
	"strings"
)

func ReplaceReferences(lines []*EnvLine, results []*ResolveResult) error {
	// Create a map of reference to value for quick lookup
	valueMap := make(map[string]string)
	for _, result := range results {
		if result.Error == nil {
			key := fmt.Sprintf("%d:%s", result.Reference.LineNumber, result.Reference.Key)
			valueMap[key] = result.Value
		}
	}

	// Replace values in lines
	for _, line := range lines {
		if line.KVReference != nil {
			key := fmt.Sprintf("%d:%s", line.LineNumber, line.Key)
			if value, ok := valueMap[key]; ok {
				line.Value = value
				line.KVReference = nil // Clear reference
			}
		}
	}

	return nil
}

func WriteEnvFile(filename string, lines []*EnvLine) error {
	var builder strings.Builder

	for _, line := range lines {
		switch line.Type {
		case LineTypeEmpty, LineTypeComment:
			builder.WriteString(line.OriginalLine)
		case LineTypeKeyValue:
			builder.WriteString(fmt.Sprintf("%s=%s", line.Key, line.Value))
		}
		builder.WriteString("\n")
	}

	// Write with secure permissions (0600 = rw-------)
	return os.WriteFile(filename, []byte(builder.String()), 0600)
}
