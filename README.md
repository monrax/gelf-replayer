# GELF Replay

A simple Go application that listens for GELF (Graylog Extended Log Format) logs on UDP port 12201, stores them locally, and allows you to replay them to another destination.

## Features

- **GELF UDP Listener**: Listens on port 12201 for incoming GELF messages
- **Local Storage**: Stores logs in JSON files organized by date
- **Replay Functionality**: Replay stored logs to any GELF-compatible destination
- **CLI Interface**: Easy-to-use command-line interface
- **Log Management**: List and clear stored logs

## Installation

1. Make sure you have Go 1.21 or later installed
2. Clone or download this repository
3. Run the following commands:

```bash
go mod tidy
go build -o gelf-replayer
```

## Usage

### Start the GELF Server

To start listening for GELF logs on port 12201:

```bash
./gelf-replayer server
```

The server will start listening on UDP port 12201 and store all incoming GELF messages.

### List Stored Logs

To see what logs have been stored:

```bash
./gelf-replayer list
```

This will show a summary of stored logs grouped by date.

### Replay Logs

To replay all stored logs to a target destination:

```bash
./gelf-replayer replay <target-host:port>
```

Example:
```bash
./gelf-replayer replay graylog.example.com:12201
```

### Clear Stored Logs

To remove all stored logs:

```bash
./gelf-replayer clear
```

## GELF Message Format

The application supports standard GELF message format with the following fields:

- `version` (string): GELF version (usually "1.1")
- `host` (string): Hostname of the source
- `short_message` (string): Short log message
- `full_message` (string, optional): Full log message
- `timestamp` (float64): Unix timestamp
- `level` (int): Log level (0-7)
- `facility` (string, optional): Facility name
- `line` (int, optional): Line number
- `file` (string, optional): File name
- Additional custom fields

## Storage

Logs are stored in the `logs/` directory in JSON files named by date (e.g., `gelf_2024-01-15.json`). Each file contains an array of GELF messages received on that date.

## Example GELF Message

```json
{
  "version": "1.1",
  "host": "my-app-server",
  "short_message": "Application started successfully",
  "timestamp": 1705123456.789,
  "level": 6,
  "facility": "my-app"
}
```

## Testing

You can test the server using netcat or any GELF-compatible client:

```bash
echo '{"version":"1.1","host":"test","short_message":"Hello GELF","timestamp":1705123456.789,"level":6}' | nc -u localhost 12201
```

## Configuration

The application uses sensible defaults:
- **Port**: 12201 (UDP)
- **Storage**: `logs/` directory
- **Replay delay**: 10ms between messages

## Building

```bash
# Build for current platform
go build -o gelf-replayer

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o gelf-replayer-linux

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o gelf-replayer.exe
```

## License

This project is open source and available under the MIT License.

