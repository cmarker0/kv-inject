package main

import (
	"bufio"
	"io"
	"os"
	"regexp"
	"strings"
)

type EnvLine struct {
	LineNumber   int
	OriginalLine string
	Type         LineType
	Key          string
	Value        string
	KVReference  *KVReference
}

type LineType int

const (
	LineTypeEmpty LineType = iota
	LineTypeComment
	LineTypeKeyValue
)

type KVReference struct {
	OriginalValue string
	KeyVaultName  string
	SecretName    string
	VersionID     string
	LineNumber    int
	Key           string
}

var kvReferencePattern = regexp.MustCompile(`^kv://([a-zA-Z0-9-]+)\.secret\.([a-zA-Z0-9-]+)(?:\.([a-zA-Z0-9-]+))?$`)

func ParseEnvFile(filename string) ([]*EnvLine, error) {
	var reader io.Reader
	if filename == "-" {
		reader = os.Stdin
	} else {
		file, err := os.Open(filename)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		reader = file
	}

	return ParseEnvReader(reader)
}

func ParseEnvReader(reader io.Reader) ([]*EnvLine, error) {
	var lines []*EnvLine
	scanner := bufio.NewScanner(reader)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		text := scanner.Text()
		line := &EnvLine{
			LineNumber:   lineNum,
			OriginalLine: text,
		}

		// Empty line
		trimmed := strings.TrimSpace(text)
		if trimmed == "" {
			line.Type = LineTypeEmpty
			lines = append(lines, line)
			continue
		}

		// Comment line
		if strings.HasPrefix(trimmed, "#") {
			line.Type = LineTypeComment
			lines = append(lines, line)
			continue
		}

		// Key-value line
		parts := strings.SplitN(text, "=", 2)
		if len(parts) == 2 {
			line.Type = LineTypeKeyValue
			line.Key = strings.TrimSpace(parts[0])
			line.Value = strings.TrimSpace(parts[1])

			// Check if value is a Key Vault reference
			if ref := parseKVReference(line.Value); ref != nil {
				ref.LineNumber = lineNum
				ref.Key = line.Key
				line.KVReference = ref
			}
		} else {
			// Invalid line, treat as comment
			line.Type = LineTypeComment
		}

		lines = append(lines, line)
	}

	return lines, scanner.Err()
}

func parseKVReference(value string) *KVReference {
	matches := kvReferencePattern.FindStringSubmatch(value)
	if matches == nil {
		return nil
	}

	ref := &KVReference{
		OriginalValue: value,
		KeyVaultName:  matches[1],
		SecretName:    matches[2],
	}

	if len(matches) > 3 && matches[3] != "" {
		ref.VersionID = matches[3]
	}

	return ref
}

func ExtractReferences(lines []*EnvLine) []*KVReference {
	var references []*KVReference
	for _, line := range lines {
		if line.KVReference != nil {
			references = append(references, line.KVReference)
		}
	}
	return references
}
