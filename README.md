# ASCII Art Web

A web-based version of the ASCII Art Generator, containerized with Docker.
This application provides a graphical user interface (GUI) where users can input text,
select a banner style, and instantly see the rendered ASCII art.

## Authors

| | |
| --- | --- |
| **Andrew Kihara** | [carsoniskihara@gmail.com](carsoniskihara@gmail.com) |
| **Stephen Jacob** | [stephenjacob815@gmail.com](stephenjacob815@gmail.com) |
| **Ryan Kikayi** | [kikayiryannkim@gmail.com](kikayiryannkim@gmail.com) |

## Features

* **Web Interface**: A clean, responsive UI built with HTML and CSS.
* **Multiple Banner Styles**: Support for `standard`, `shadow`, and `thinkertoy` font styles.
* **Configurable Server**:
  * **Custom Port**: Select the listening port via CLI flags.
  * **Logging**: Toggle request logging on/off.
  * **Color Output**: Toggle colored HTTP status logs.
* **Robust Backend**:
* **Graceful Shutdown**: Handles active requests before closing when receiving interrupt signals.
  * **Middleware**: Logging logic separated from core business logic.
* **Error Handling**: Custom error pages for 404, 405, and 400 status codes.

## Project Structure

```text
.
├── ascii/
│   ├── generator.go      # Orchestrates parsing and rendering logic
|   ├── generator_test.go
│   ├── render.go         # Core algorithm for stitching ASCII runes
│   ├── render_test.go
│   ├── retrieval.go      # File I/O for loading banner files
│   └── retrieval_test.go
├── banners/
│   ├── shadow.txt
│   ├── standard.txt
│   └── thinkertoy.txt
├── handlers/
│   ├── handlers.go       # HTTP Handlers (Home & ASCII generation)
│   └── handlers_test.go  # Integration tests for handlers
├── middleware/
│   └── logger.go         # Logging middleware with color support
├── templates/
│   ├── Error.html        # Error page template
│   ├── index.html        # Main web template
│   └── style.css         # UI styling
├── compose.yaml          # Docker Compose configuration
├── Dockerfile            # Multi-stage Docker build
├── go.mod
└── main.go               # Entry point, config, and graceful shutdown

```

## Getting Started

### Prerequisites

* [Go 1.24+](https://go.dev/dl/) (for local development)
* [Docker](https://www.docker.com/get-started/)

### Running with Docker (Recommended)

1. Clone the repository and navigate to the project folder.
2. Run the server using Docker Compose:

    ```bash
    docker compose up --build
    ```

3. Open your browser and navigate to: [http://localhost:8080](https://www.google.com/search?q=http://localhost:8080)

### Running Locally with Go

You can run the server directly with Go and utilize the command-line flags.

**Default Run (Port 8080, Logging Enabled):**

```bash
go run .
```

**Custom Port and Flags:**

```bash
# Run on port 9000 with logging and no colours
go run . -port=9000 -color=false

# Run on port 3000 and disable logging entirely
go run . -port=3000 -log=false
```

| Flag | Type | Default | Description |
| --- | --- | --- | --- |
| `-port` | `int` | `8080` | Port to run the server on. |
| `-log` | `bool` | `true` | Enable request logging. |
| `-color` | `bool` | `true` | Enable colored logging output. |

### Usage

1. **Enter Text**: Type your message in the text area.
2. **Select Banner**: Choose between `standard`, `shadow`, or `thinkertoy`.
3. **Generate**: Click the "Generate" button to view results.

### Shutdown

Stop the server by pressing `Ctrl+C`. The server supports graceful shutdown, ensuring any processing requests are completed before exiting.

If running via Docker:

```bash
docker compose down
```

## Implementation Details

### Modular Architecture

* **`main.go`**: Handles flag parsing, server configuration, signal handling (SIGTERM/SIGINT), and graceful shutdown context.
* **`handlers/`**: Contains the logic for `HomeHandler` (serving the form) and `AsciiHandler` (validating input and generating art).
* **`middleware/`**: Contains `LoggingMiddleware`, which wraps requests to log method, path, status code, and latency.

### Core Logic (`/ascii`)

The backend logic remains decoupled in the `ascii` package, handling file retrieval, escape sequence parsing, and the rendering algorithm.

## Testing

Run the full test suite (including logic and handler tests):

```bash
go test ./...
```
