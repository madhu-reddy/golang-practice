## Overview

This project demonstrates Go best practices for building a production-ready service with:

- **Configuration Management** - Generic, extensible configuration loading from environment variables
- **Version Management** - Centralized version information

## Project Structure

```
packages/
├── go.mod                  # Module definition
├── go.sum                  # Dependency checksums
├── readme.md               # This file
├── cmd/
│   └── packages-test/
│       └── main.go         # Entry point
├── pkg/
│   ├── config/
│   │   └── config.go       # Configuration management
│   └── version/
│       └── version.go      # Version information
└── bin/
    ├── .env                # Environment configuration
    └── packages-test       # Compiled binary
```

## Packages

### pkg/config

Centralized configuration management using Go generics for extensibility. Uses `github.com/ardanlabs/conf/v3` for parsing environment variables and command-line arguments.

#### ServerConfig

Base configuration struct shared by all servers:

```go
type ServerConfig struct {
    LogLevel   string `conf:"default:info,env:LOG_LEVEL"`
    LogFile    string `conf:"env:LOG_FILE"`
    LogConsole bool   `conf:"default:true,env:LOG_CONSOLE"`
    Verbose    bool   `conf:"default:false,env:VERBOSE"`
}
```

#### LoadServerConfigWith[T]

Generic function that loads the base `ServerConfig` plus any custom configuration struct you define:

```go
func LoadServerConfigWith[T any](appName, version string) (ServerConfig, bool, T, error)
```

**Parameters:**
- `T` (type parameter) - Any struct type containing your app-specific configuration fields
- `appName` - Name of your application (used in help text)
- `version` - Version string (used in help text)

**Returns:**
- `ServerConfig` - The base server configuration with logging settings
- `bool` - True if `--help` was requested (caller should exit gracefully)
- `T` - Your custom configuration struct populated from environment variables
- `error` - Non-nil if configuration parsing failed

**Usage Example:**

```go
// Define your custom config
type ExtraConfig struct {
    SnipeIT struct {
        BaseURL  string        `conf:"env:SNIPEIT_BASE_URL"`
        APIToken string        `conf:"env:SNIPEIT_API_TOKEN"`
        Timeout  time.Duration `conf:"default:30s,env:SNIPEIT_TIMEOUT"`
    }
}

// Load both base and custom config
cfg, showVersion, extra, err := config.LoadServerConfigWith[ExtraConfig]("packages-test", "v0.1.0")
if err != nil {
    fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
    os.Exit(1)
}
if showVersion {
    fmt.Println(version.GetVersionString(commandName))
    os.Exit(0)
}

// Use configs
fmt.Println(cfg.LogLevel)          // from ServerConfig (base config)
fmt.Println(extra.SnipeIT.BaseURL) // from ExtraConfig (your custom config)
```

**Example Output:**

Given this `.env` file:
```env
LOG_LEVEL=debug
SNIPEIT_BASE_URL=https://assets.example.com/api/v1
SNIPEIT_API_TOKEN=your-api-token
SNIPEIT_TIMEOUT=60s
```

The returned values would be:
```go
cfg.LogLevel           // "debug"
cfg.LogConsole         // true (default)
cfg.Verbose            // false (default)
extra.SnipeIT.BaseURL  // "https://assets.example.com/api/v1"
extra.SnipeIT.APIToken // "your-api-token"
extra.SnipeIT.Timeout  // 60s
```

> **Note:** The function returns two separate config objects:
> - `cfg` contains the standard `ServerConfig` fields (logging settings) - these are the same across all apps
> - `extra` contains your custom `T` struct fields - these are specific to your application
>
> This separation keeps the base logging config consistent while letting each app define its own settings.

This pattern allows you to reuse the standard logging configuration across multiple applications while adding app-specific settings

### pkg/version

Version management utilities.

- `Version` - Current version constant (0.1.0)
- `GetVersionString(name)` - Format version for display

## Configuration

The application is configured via environment variables. Create a `.env` file or set them directly:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `SNIPEIT_BASE_URL` | Yes | - | SnipeIT API base URL |
| `SNIPEIT_API_TOKEN` | Yes | - | API authentication token |
| `SNIPEIT_TIMEOUT` | No | 30s | Request timeout |
| `LOG_LEVEL` | No | info | Logging verbosity |
| `LOG_FILE` | No | - | Optional log file path |
| `LOG_CONSOLE` | No | true | Enable console logging |
| `VERBOSE` | No | false | Verbose mode |

### Example `.env`

```env
SNIPEIT_BASE_URL=https://assets.example.com/api/v1
SNIPEIT_API_TOKEN=your-api-token
SNIPEIT_TIMEOUT=60s
LOG_LEVEL=debug
```

## Usage

### Build

```bash
go build -o bin/packages-test ./cmd/packages-test
```

### Run

```bash
# With .env file
./bin/packages-test

# Or with environment variables
SNIPEIT_BASE_URL=https://assets.example.com/api/v1 \
SNIPEIT_API_TOKEN=your-token \
./bin/packages-test
```

### Help

```bash
./bin/packages-test --help
```

**Example Output:**
```
Usage: packages-test [options]

Options:
      --app-config-log-level        Log level (default: info) [$LOG_LEVEL]
      --app-config-log-file         Log file path [$LOG_FILE]
      --app-config-log-console      Enable console logging (default: true) [$LOG_CONSOLE]
      --app-config-verbose          Verbose mode (default: false) [$VERBOSE]
      --extra-snipe-it-base-url     SnipeIT API base URL [$SNIPEIT_BASE_URL]
      --extra-snipe-it-api-token    SnipeIT API token [$SNIPEIT_API_TOKEN]
      --extra-snipe-it-timeout      Request timeout (default: 30s) [$SNIPEIT_TIMEOUT]
      --help                        Display this help
      --version                     Display version
```

### Error Examples

**Missing required environment variable:**
```bash
./bin/packages-test
```

**Output:**
```
Config loaded: LogLevel=info, Verbose=false
SNIPEIT_BASE_URL is required
```
Exit code: 2

**Missing API token:**
```bash
SNIPEIT_BASE_URL=https://assets.example.com/api/v1 ./bin/packages-test
```

**Output:**
```
Config loaded: LogLevel=info, Verbose=false
SNIPEIT_API_TOKEN is required
```
Exit code: 2

**Invalid boolean value:**
```bash
./bin/packages-test --app-config-verbose=notabool
```

**Output:**
```
Failed to load config: parsing config: strconv.ParseBool: parsing "notabool": invalid syntax
```
Exit code: 1

**Invalid duration value:**
```bash
./bin/packages-test --extra-snipe-it-timeout=invalid
```

**Output:**
```
Failed to load config: parsing config: time: invalid duration "invalid"
```
Exit code: 1

**Invalid type value:**
```bash
./bin/packages-test --app-config-log-level=123abc
```

**Output:**
```
Config loaded: LogLevel=123abc, Verbose=false
SNIPEIT_BASE_URL is required
```
Exit code: 2

## Dependencies

| Package | Purpose |
|---------|---------|
| `github.com/ardanlabs/conf/v3` | Configuration parsing |
| `github.com/joho/godotenv` | Load `.env` files |

## Requirements

- Go 1.23.0 or later
