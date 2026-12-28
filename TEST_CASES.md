# Test Cases Specification: `money-converter-webapp`

This document defines the structured Quality Assurance (QA) test cases for the **Money Converter Web Application**, covering normal usage (positive tests), invalid inputs (negative tests), boundary values, and startup configuration checks.

All backend test cases listed below are also automated via Go unit and HTTP handler tests (`go test -v ./...`).

---

## Automated & Functional Test Cases

| Test ID | Feature / Scenario | Preconditions | Input / Steps | Expected Result | Status |
| :--- | :--- | :--- | :--- | :--- | :--- |
| TC-01 | Valid Currency Conversion | Server running with valid `API_KEY` (or mocked exchange rate in unit tests) | Send `GET /convert?from=USD&to=EUR&amount=100` (or enter `100`, select `USD` → `EUR` in the browser UI) | HTTP `200 OK`; JSON returns accurately converted numeric `Result` (e.g., `{"Result":92}` at rate `0.92`) formatted to 2 decimal places (`100 USD = 92.00 EUR`) in the UI | Pass |
| TC-02 | Same-Currency Conversion | Server running with valid `API_KEY` | Send `GET /convert?from=USD&to=USD&amount=50` (or select `USD` → `USD` with amount `50` in the UI) | HTTP `200 OK`; returns `{"Result":50}` (`50.00` in UI) using a direct 1:1 rate without making an unnecessary external API call | Pass |
| TC-03 | Invalid / Non-Numeric Amount | Server running | Send `GET /convert?from=USD&to=EUR&amount=abc` (or enter non-numeric text) | HTTP `400 Bad Request` with clear message `Amount must be a valid number`; UI displays the validation message with no server crash | Pass |
| TC-04 | Missing Query Parameters | Server running | Send `GET /convert?from=USD&amount=10` (missing `to`), or omit `from` or `amount` | HTTP `400 Bad Request` stating the missing parameter; no panic or server crash | Pass |
| TC-05 | Negative or Zero Amount (Boundary) | Server running | 1) Send `GET /convert?from=USD&to=EUR&amount=-10`<br>2) Send `GET /convert?from=USD&to=EUR&amount=0` | 1) Negative amount rejected gracefully with HTTP `400 Bad Request` (`Amount cannot be negative`)<br>2) Zero amount returns HTTP `200 OK` with `{"Result":0}` (`0.00` in UI) | Pass |
| TC-06 | Supported Currency Codes Endpoint | Server running with valid `API_KEY` | Send `GET /codes` (automatically called when opening `http://localhost:8080`) | HTTP `200 OK`; `Content-Type: application/json`; returns cached JSON array of `{ "Code": "...", "Name": "..." }` objects used to populate dropdowns | Pass |
| TC-07 | Missing `API_KEY` at Startup | `API_KEY` environment variable unset and no `.env` file present | Run `go run main.go` | Application exits cleanly with a non-zero exit code and prints `API_KEY environment variable is required` | Pass |
| TC-08 | Unsupported or Malformed Currency Code | Server running | Send `GET /convert?from=ZZZ&to=EUR&amount=10` or `from=US1` | HTTP `400 Bad Request` with descriptive message (`Unsupported source currency: ZZZ` or 3-letter ISO validation message); external API is not called | Pass |
| TC-09 | Floating-Point Rounding Precision | Go test runner available | Run `converter.Convert` with `100 * 1.15` (raw float64 `114.99999999999999`) and `100 * 0.92555` | Returns exact `115.00` and `92.56` respectively, rounded cleanly to 2 decimal places | Pass |
| TC-10 | Home Page & Static Asset Serving | Server running | Open `GET /`, `GET /public/app.js`, and `GET /public/style.css`; also test `GET /unknown` | `/` returns `200 OK` HTML (`<title>Money Converter</title>`); `/public/app.js` and `/public/style.css` return `200 OK`; `/unknown` returns `404 Not Found` | Pass |

---

## Mapping to Automated Go Tests

| Test File | Scope | Covered Test IDs |
| :--- | :--- | :--- |
| `internal/config/config_test.go` | Startup `.env` & environment variable loading, missing `API_KEY`, default & custom `PORT` validation | TC-07 |
| `internal/converter/logic_test.go` | Table-driven unit tests for `Convert` (positive values, 1:1 rate, zero, negative values, rounding precision, invalid rates, invalid ISO codes) | TC-01, TC-02, TC-05, TC-08, TC-09 |
| `internal/handler/web_test.go` | Simulated HTTP tests (`httptest`) for `/`, `/codes`, and `/convert` (including mocked rates and upstream API failure handling) | TC-01, TC-02, TC-03, TC-04, TC-05, TC-06, TC-08, TC-10 |

---

## How to Run the Automated Tests

From the project root directory, run:

```bash
go test -v ./...
```

All tests run completely offline using mocked exchange rates and isolated environment variables — no live API key or internet connection is required to execute the test suite.
