# kv-inject

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A fast, concurrent CLI tool for injecting Azure Key Vault secrets into .env files.

## Overview

`kv-inject` reads environment template files containing Azure Key Vault references and replaces them with actual secret values.

## Features

- ⚡ **Concurrent secret resolution** - Batched, parallel fetching from Azure Key Vault
- 📝 **Format preserving** - Maintains comments, empty lines, and formatting
- 🌍 **Cross-platform** - Universal binaries for macOS, Windows, and Linux
- 📦 **Self-contained binary** - No runtime dependencies required after build
- 🛠️ **Easy to use** - Simple CLI with sensible defaults and configurable options

## Installation

### Pre-built Binaries

Download the latest release from the [Releases](https://github.com/cmarker0/kv-inject/releases) page.

### Homebrew (macOS)

*Coming Soon*

## Usage

### Basic Usage

```bash
kv-inject
```

By default, reads from `.env.template` and writes to `.env`.

### Custom Files

```bash
kv-inject --input .env.production.template --output .env.production
```

### Adjust Concurrency

```bash
kv-inject --concurrency 10
```

### Piping Support

Use `-` for input/output to enable piping:

```bash
# Read from stdin, write to stdout
cat .env.template | kv-inject -i - -o - > .env

# Pipe output to another command
kv-inject -o - | grep -v "^#" > .env.clean

# Read from stdin
echo "SECRET=kv://my-vault.secret.my-secret" | kv-inject -i - -o .env

# Chain with other tools
cat .env.template | kv-inject -i - -o - | docker run -i --rm myimage
```

When output is piped or redirected:
- Status messages are suppressed (only errors go to stderr)
- ANSI color codes are automatically disabled
- Clean output suitable for further processing

### Full Options

```bash
kv-inject --help
```

```text
Inject Azure Key Vault secrets into environment files

Usage:
  kv-inject [flags]

Flags:
  -i, --input string       Input .env template file (use '-' for stdin) (default ".env.template")
  -o, --output string      Output .env file (use '-' for stdout) (default ".env")
      --concurrency int    Number of concurrent batches (default 5)
  -h, --help              help for kv-inject
```

## Key Vault Reference Format

Use the following format in your template files:

```
kv://<keyvault_name>.secret.<secret_name>[.<version_id>]
```

### Examples

**Basic reference (latest version):**

```bash
DATABASE_PASSWORD=kv://my-vault.secret.db-password
```

**Specific version:**

```bash
API_KEY=kv://my-vault.secret.api-key.a1b2c3d4e5f6
```

**Complete .env.template example:**

```bash
# Database configuration
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=admin
DATABASE_PASSWORD=kv://prod-vault.secret.db-password

# API Keys
STRIPE_API_KEY=kv://prod-vault.secret.stripe-api-key
SENDGRID_API_KEY=kv://prod-vault.secret.sendgrid-api-key

# Fixed values (no Key Vault reference)
NODE_ENV=production
LOG_LEVEL=info
```

## Authentication

`kv-inject` uses Azure's `DefaultAzureCredential` which supports multiple authentication methods in order:

1. **Environment variables** (`AZURE_CLIENT_ID`, `AZURE_TENANT_ID`, `AZURE_CLIENT_SECRET`)
2. **Managed Identity** (when running in Azure)
3. **Azure CLI** (`az login`)
4. **Azure PowerShell**
5. **Interactive browser** (fallback)

### Local Development

```bash
# Login with Azure CLI
az login

# Run kv-inject
kv-inject
```

## Required Azure Permissions

The authenticated identity needs the following permissions on the Key Vault:

- `Key Vault Secrets User` role, or
- `Get` permission for secrets in an access policy

## Development

### Prerequisites

- Go 1.23 or later
- Azure CLI (for local authentication)

### Build from Source

```bash
# Clone the repository
git clone https://github.com/YOUR_USERNAME/kv-inject.git
cd kv-inject

# Build for local development
make dev

# Run
./kv-inject
```

### Run Tests

```bash
make test
```

### Build All Platforms

```bash
make build
```

### Install Locally (macOS)

```bash
make install
```

## How It Works

1. **Parse** - Reads the input template file and identifies Key Vault references
2. **Extract** - Extracts all Key Vault references from the file
3. **Resolve** - Fetches secrets from Azure Key Vault concurrently (batched by vault)
4. **Replace** - Replaces references with actual secret values
5. **Write** - Writes the output file with secure permissions (0600)

### Concurrency Model

- References are grouped by Key Vault name
- Each vault's secrets are processed in batches of 20
- Configurable number of concurrent batches (default: 5)
- Within each batch, secrets are resolved in parallel

This approach optimizes throughput while respecting Azure Key Vault rate limits.

## Error Handling

- **Partial failures allowed**: If some secrets fail to resolve, successfully resolved secrets are still written
- **Detailed error messages**: Extracts human-readable error messages from Azure responses
- **Exit code 1**: Returns non-zero exit code if any secret fails to resolve

## Security Considerations

- Output files are written with `0600` permissions (owner read/write only)
- Never commit `.env` files to version control (use `.gitignore`)
- Template files (`.env.template`) are safe to commit as they contain references, not actual secrets
- Secrets are only held in memory during the resolution process

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

For issues and questions, please open an issue on GitHub.
