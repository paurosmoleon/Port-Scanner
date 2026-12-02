# TCP Port Scanner

A simple TCP port scanner written in Go. This project scans a target host for open TCP ports and displays the results in the terminal.

Built as a personal learning project to practice Go programming, networking, and working with TCP connections.

## Features

- Scan TCP ports from 1 to 65535.
- Identify open ports on a target host.
- Display open ports directly in the terminal.
- Lightweight and easy to use.
- Written entirely in Go using the standard library.

## Requirements

- [Go](https://go.dev/dl/) 1.18 or later.

## Installation

Clone the repository:

```bash
git clone git@github.com:paurosmoleon/Port-Scanner.git
```

Navigate to the project directory:

```bash
cd Port-Scanner
```

## Usage

Run the scanner by providing the target IP address as an argument:

```bash
go run main.go 127.0.0.1
```

Replace `127.0.0.1` with the IP address of the host you want to scan.

### Example output

```text
--------TCP PORTS--------
Port: 80 is Open
Port: 443 is Open
Port: 8080 is Open
```

The output will depend on the target host and the services listening on its ports.

If no open ports are found, the scanner will display a message indicating that no open ports were detected.

## How It Works

The scanner iterates through TCP ports from 1 to 65535 and attempts to establish a TCP connection to each port.

- If the connection succeeds, the port is considered open.
- If the connection fails, the scanner moves on to the next port.

The scanner uses Go's `net` package to establish TCP connections.

## Limitations

This is an early version of the project.

- The scanner checks ports sequentially.
- The port range is currently fixed from 1 to 65535.
- There is no configurable connection timeout.
- The scanner only checks TCP ports.
- It does not identify the services running on open ports.

These features may be added in future versions.

## Future Improvements

Planned improvements include:

- Concurrent port scanning using goroutines and channels.
- Configurable port ranges and connection timeouts.
- Service identification for open ports.
- Exporting scan results to JSON or CSV.
- Improved command-line arguments and error handling.


## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

Copyright (c) 2026 Pau
