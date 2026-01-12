# Kafka Consumer Config Example

A Go application demonstrating struct-based configuration using environment variables with [godotenv](https://github.com/joho/godotenv) and [ardanlabs/conf](https://github.com/ardanlabs/conf).

## Overview


### Example `.env` File

```bash
# Kafka Connection
KAFKA_BROKERS=kafkatest1:9092,kafkatest2:9092,kafkatest3:9092
KAFKA_TOPIC=events
KAFKA_CONSUMER_GROUP=my-app-consumer
KAFKA_SESSION_TIMEOUT=30s

# TLS Configuration (optional)
KAFKA_TLS_ENABLED=false
# KAFKA_TLS_CERT=/path/to/client.pem
# KAFKA_TLS_KEY=/path/to/client-key.pem
# KAFKA_TLS_CA=/path/to/ca.pem

# Logging
LOG_LEVEL=debug
LOG_FORMAT=json
```

## Usage

### Run with `.env` file

```bash
# Create .env file first
go run main.go
```

### Run with inline environment variables

```bash
KAFKA_BROKERS=localhost:9092 KAFKA_TOPIC=test go run main.go
```

### Run with exported variables

```bash
export KAFKA_BROKERS=localhost:9092
export KAFKA_TOPIC=test
go run main.go
```

### Show help

```bash
go run main.go --help
```

## Example Output

```
Brokers: [kafkatest1:9092 kafkatest2:9092 kafkatest3:9092]
Topic: events
Group: my-app-consumer
TLS: false
```

## How It Works

### 1. Auto-load `.env` File

```go
import _ "github.com/joho/godotenv/autoload"
```

The blank import (`_`) runs the package's `init()` function, which automatically loads `.env` into `os.Environ()`.


### 2. Define Config Struct with Tags

```go
type Config struct {
    Kafka struct {
        Brokers []string `conf:"env:KAFKA_BROKERS,required"`
        Topic   string   `conf:"env:KAFKA_TOPIC,default:events"`
    }
}
```

Tags tell `conf.Parse()` how to populate each field.

### 3. Parse Environment into Struct

```go
var cfg Config
conf.Parse("", &cfg)
```

`conf.Parse()` uses reflection to:
1. Read struct tags
2. Fetch matching environment variables
3. Convert types (string → []string, duration, bool, etc.)
4. Write values to struct fields

## Tag Reference

| Tag | Example | Description |
|-----|---------|-------------|
| `env:VAR_NAME` | `env:KAFKA_BROKERS` | Environment variable name |
| `required` | `required` | Fail if not set |
| `default:value` | `default:30s` | Default value if not set |
| `mask` | `mask` | Hide value in logs (for secrets) |

## Type Conversions

| Env Value | Go Type | Result |
|-----------|---------|--------|
| `"hello"` | `string` | `"hello"` |
| `"42"` | `int` | `42` |
| `"true"` | `bool` | `true` |
| `"30s"` | `time.Duration` | `30 * time.Second` |
| `"a,b,c"` | `[]string` | `[]string{"a", "b", "c"}` |

## Project Structure

```
kafka-config-example/
├── main.go          # Application code
├── .env             # Environment variables (git-ignored)
├── .env.example     # Example env file (committed)
├── go.mod           # Go module file
├── go.sum           # Dependency checksums
└── README.md        # This file
```


## Dependencies

| Package | Purpose |
|---------|---------|
| [godotenv](https://github.com/joho/godotenv) | Load `.env` file into environment |
| [ardanlabs/conf](https://github.com/ardanlabs/conf) | Map environment to struct |

