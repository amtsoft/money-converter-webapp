# Money Converter Web App

A lightweight Go web application for real-time currency conversion powered by [ExchangeRate-API](https://www.exchangerate-api.com/).

Users can convert amounts between any supported international currencies, save up to **3 favorite currency pairs** for one-click loading, and view their **5 most recent conversions** stored locally in the browser.

---

## Prerequisites

Before running the application, make sure you have:

1. **Go 1.22 or later** (matching `go.mod`) — download from [go.dev/dl](https://go.dev/dl/).
   Verify your installation with:
   ```bash
   go version
   ```
2. **An ExchangeRate-API key** — sign up for a free API key at [exchangerate-api.com](https://www.exchangerate-api.com/).

---

## Installation & Configuration

### 1. Clone the repository and download dependencies

```bash
git clone https://github.com/amtsoft/money-converter-webapp.git
cd money-converter-webapp
go mod download
```

### 2. Configure environment variables

The application requires `API_KEY` to fetch exchange rates and optionally accepts `PORT` (defaults to `8080`). You can provide these using **either** a local `.env` file or your terminal's environment variables.

#### Option A: Create a `.env` file in the project root (recommended for local development)

Copy the provided `.env.example` template (`.env` is already ignored by Git in `.gitignore`):

```bash
cp .env.example .env
```

Then edit `.env` and replace the placeholder with your real API key:

```env
API_KEY=your_exchangerate_api_key_here
PORT=8080
```

#### Option B: Set environment variables directly in your terminal

- **macOS / Linux (bash or zsh):**
  ```bash
  export API_KEY="your_exchangerate_api_key_here"
  export PORT="8080"
  ```

- **Windows (PowerShell):**
  ```powershell
  $env:API_KEY="your_exchangerate_api_key_here"
  $env:PORT="8080"
  ```

> **Note:** If `API_KEY` is not set in `.env` or your shell environment, the server will exit immediately with a clear startup error: `API_KEY environment variable is required`.

---

## Running the Application

Start the local web server from the project root directory:

```bash
go run main.go
```

Once started, you will see:

```text
Starting money converter server on http://localhost:8080
```

Open your web browser and visit **[http://localhost:8080](http://localhost:8080)** (or your configured custom `PORT`).

### HTTP Endpoints

| Method & Path | Description |
| :--- | :--- |
| `GET /` | Renders the Money Converter HTML web interface (`cmd/web/templates/index.html`). |
| `GET /codes` | Returns the cached JSON list of supported currencies (`Code` and `Name`). |
| `GET /convert?from=USD&to=EUR&amount=100` | Validates inputs, fetches the exchange rate (using a 1:1 shortcut when `from == to`), and returns JSON `{"Result": 92}`. |
| `GET /public/*` | Serves static browser assets (`app.js` and `style.css`). |

---

## Running Tests

Run the full automated unit and HTTP handler test suite with verbose output:

```bash
go test -v ./...
```

All tests run offline using mocked exchange rates and isolated environment variables — no live API key or internet access is needed to run tests.

For the full structured QA test case table (positive, negative, and boundary test scenarios), see [TEST_CASES.md](TEST_CASES.md).

---

## Project Structure

The codebase is organized using Go's `internal/` layout to keep configuration, conversion logic, and HTTP handling cleanly separated:

```text
money-converter-webapp/
├── cmd/
│   └── web/
│       └── templates/
│           └── index.html        # Main HTML page template
├── internal/
│   ├── config/
│   │   ├── config.go             # .env / environment loading, API_KEY validation, PORT default
│   │   └── config_test.go        # Unit tests for configuration loading and validation
│   ├── converter/
│   │   ├── logic.go              # ConversionRequest, validation, rounding, Convert, and API calls
│   │   └── logic_test.go         # Table-driven unit tests for conversion math and edge cases
│   └── handler/
│       ├── web.go                # Handler struct, startup template parsing, /, /codes, /convert routes
│       └── web_test.go           # httptest tests for HTTP routes and validation responses
├── public/
│   ├── app.js                    # Frontend logic (debounced conversion, favorites, history)
│   └── style.css                 # Application stylesheet
├── .env.example                  # Safe placeholder template for local .env setup
├── .gitignore
├── go.mod
├── go.sum
├── LICENSE
├── main.go                       # Thin entrypoint wiring config -> converter -> handler -> HTTP server
├── README.md                     # Setup, configuration, usage, and testing documentation
└── TEST_CASES.md                 # Structured QA test case specification table
```

---

## License

This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.
