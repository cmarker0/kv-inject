# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`kv-inject` is a CLI tool that resolves Azure Key Vault secret references in environment files. It reads a template file containing special Key Vault reference syntax and replaces them with actual secret values from Azure Key Vault.

**Reference format:** `kv://<keyvault_name>.secret.<secret_name>[.<version_id>]`

Example:

```env
DATABASE_PASSWORD=kv://my-vault.secret.db-password
API_KEY=kv://my-vault.secret.api-key.abc123
```

## Build Commands

### Development

```bash
make dev              # Quick local build (outputs ./kv-inject)
make test             # Run all tests
make clean            # Remove build artifacts
```

### Production Builds

```bash
make build            # Build all platform binaries
make darwin-universal # macOS universal binary (Intel + Apple Silicon)
make install          # Install universal macOS binary to /usr/local/bin
```

### Release

```bash
make VERSION=v1.0.0 checksums  # Build all platforms, create archives, generate checksums
```

The Makefile supports cross-compilation for:

- macOS (universal, arm64, amd64)
- Windows (amd64, arm64)
- Linux (amd64, arm64)

## Architecture

The codebase follows a pipeline architecture with four main stages:

### 1. **Parser** (`parser.go`)

- Parses `.env` template files line-by-line
- Identifies Key Vault references using regex: `kv://([a-zA-Z0-9-]+)\.secret\.([a-zA-Z0-9-]+)(?:\.([a-zA-Z0-9-]+))?`
- Creates `EnvLine` structs that preserve original formatting (comments, empty lines, key-value pairs)
- Extracts `KVReference` objects for lines containing Key Vault references

**Key types:**

- `EnvLine`: Represents a single line with metadata (type, key, value, reference)
- `KVReference`: Parsed Key Vault reference (vault name, secret name, optional version)
- `LineType`: Empty, Comment, or KeyValue

### 2. **Resolver** (`resolver.go`)

- Resolves Key Vault references to actual secret values using Azure SDK
- Uses `azidentity.DefaultAzureCredential` for authentication
- **Concurrency strategy:**
  - Groups references by Key Vault name
  - Processes in batches of 20 secrets per vault
  - Configurable concurrency limit (default: 5 concurrent batches)
  - Each batch resolves secrets concurrently within itself
- **Client pooling:** Maintains a thread-safe map of Key Vault clients (one per vault)
- **Error handling:** Extracts detailed error messages from Azure Key Vault JSON responses

### 3. **Writer** (`writer.go`)

- Replaces Key Vault references with resolved values
- Preserves original file formatting (comments, empty lines, whitespace)
- Writes output with secure file permissions (0600 = owner read/write only)
- Supports writing to stdout via `WriteEnvWriter()` for piping workflows

### 4. **Main** (`main.go`)

- CLI built with Cobra framework
- Default flags: `--input .env.template`, `--output .env`, `--concurrency 5`
- Colored output using ANSI escape codes (defined in `colors.go`)
- Supports `-` for stdin/stdout to enable piping workflows
- Suppresses status messages when writing to stdout
- Flow: Parse → Extract → Resolve → Replace → Write

## Color Output

The CLI uses ANSI escape codes for colored terminal output. Common color functions are in `colors.go`:

- `Green()/BoldGreen()` - Success messages
- `Red()/BoldRed()` - Errors
- `Yellow()` - Warnings and references
- `Blue()/BoldBlue()` - File paths
- `Cyan()` - Informational messages

**Terminal detection:** Colors are automatically disabled when output is piped or redirected (using `golang.org/x/term.IsTerminal()`). The `InitColors()` function is called at startup to detect if stdout is a terminal.

## CI/CD

GitHub Actions workflow (`.github/workflows/release.yml`):

- Triggers on tag push (`v*`) or manual dispatch
- Uses macOS runner (required for `lipo` to create universal binaries)
- Runs `make VERSION=$VERSION checksums` to build all platforms
- Creates GitHub release using `gh` CLI (native GitHub tool)
- Uploads archives and checksums

## Key Implementation Details

### Concurrency Model

The resolver uses a two-level concurrency approach:

1. **Vault-level batching:** References grouped by vault, processed in batches of 20
2. **Secret-level parallelism:** Within each batch, individual secrets resolved concurrently
3. **Semaphore control:** Limits concurrent batches via buffered channel

### Error Handling Philosophy

- Azure Key Vault errors are parsed from JSON responses to extract human-readable messages
- Partial failures are allowed: some secrets can fail while others succeed
- Failed secrets are reported individually with context (reference + error)
- Exit code 1 if any secret fails to resolve

### File Format Preservation

The parser/writer design ensures:

- Original line formatting is preserved (including trailing whitespace)
- Comments and empty lines pass through unchanged
- Only values matching Key Vault references are modified

### Piping Support

The tool supports Unix-style piping for integration with other commands:

**Parser (`parser.go`):**
- `ParseEnvFile()` accepts `-` as filename to read from stdin
- Internally uses `ParseEnvReader()` which accepts any `io.Reader`

**Writer (`writer.go`):**
- `WriteEnvFile()` accepts `-` as filename to write to stdout
- `WriteEnvWriter()` writes to any `io.Writer` for flexible output

**Main (`main.go`):**
- Detects when `--output -` is used and suppresses status messages
- Only errors are written to stderr when piping
- Colors are disabled via `InitColors()` when not a terminal

Example usage:
```bash
cat .env.template | kv-inject -i - -o - | grep -v "^#"
```
