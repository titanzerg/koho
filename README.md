# koho-timesheet

CLI helper for Koho TTS timesheet actions (start/stop + patch/confirm) and CSV-driven entries.

## Requirements

- Go 1.22+ (tested with current module version)
- A valid session cookie and authenticity token

## Setup

1) Copy `.env.example` to `.env` and fill values.
2) Keep `input.csv` in the project root or pass `-input`.

## Usage

Run the CLI:

```bash
go run ./cmd/koho
```

Start working then stop (default):

```bash
go run ./cmd/koho
```

Start only:

```bash
go run ./cmd/koho -start-only
```

Stop only:

```bash
go run ./cmd/koho -stop-only
```

Delay before stop (seconds):

```bash
go run ./cmd/koho -wait 600
```

Create work sessions from CSV for one day:

```bash
go run ./cmd/koho -i 16
```

Create work sessions for a day range (skips days without data):

```bash
go run ./cmd/koho -i 22-25
```

Custom input file:

```bash
go run ./cmd/koho -i 16 -input /path/to/input.csv
```

Enable debug (prints request details, cookies redacted):

```bash
go run ./cmd/koho -debug
```

## Key .env values

Required for API access:

- `KOHO_COOKIE`
- `AUTH_TOKEN`
- `ACTIVE_COMPANY_ID`

Required for CSV work sessions:

- `WORK_SESSION_CUSTOMER_ID`
- `WORK_SESSION_RATE_LEVEL_ID`
- `WORK_SESSION_PRICE_PER_HOUR`
- `WORK_SESSION_TASK_ID` (or `TASK_ID`)
- `WORK_SESSION_AUTH_TOKEN` (can reuse `AUTH_TOKEN`)

Optional headers (if needed to match browser/Postman):

- `KOHO_ORIGIN`
- `KOHO_CSRF_TOKEN`
- `KOHO_HEADERS` (use `||` as separator)
- `KOHO_HEADER_1`, `KOHO_HEADER_2`, ...

## Notes

- The CSV reader expects a `Date` in `MM/DD/YYYY` and reads the `Activity / Task Description` column.
- For `-i`, the tool prints activities, then creates AM/PM work sessions, patches details, and confirms each session.
