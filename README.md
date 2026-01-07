# Oura Stats Fetcher

A simple Go application that periodically fetches your Oura Ring statistics via the Oura API v2 and saves them to disk.

## Features

- Fetches daily activity, sleep, and heart rate data from Oura API v2
- Configurable time period for data retrieval
- Periodic automatic fetching with customizable intervals
- Saves data as JSON files organized by timestamp
- Graceful shutdown handling
- Easy configuration via environment variables

## Prerequisites

- Go 1.16 or higher
- Oura Ring account with API access
- Personal Access Token from Oura Cloud

## Getting Your Oura API Token

1. Visit https://cloud.ouraring.com/personal-access-tokens
2. Log in with your Oura account
3. Create a new Personal Access Token
4. Copy the token for use in the configuration

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd oura-stats
```

2. Copy the example environment file:
```bash
cp .env.example .env
```

3. Edit `.env` and add your Oura API token:
```bash
OURA_API_TOKEN=your_actual_token_here
```

4. Build the application:
```bash
go build -o oura-stats
```

## Configuration

Configure the application using environment variables in the `.env` file:

| Variable | Description | Default |
|----------|-------------|---------|
| `OURA_API_TOKEN` | Your Oura API token (required) | - |
| `FETCH_INTERVAL_MINUTES` | How often to fetch data (in minutes) | 60 |
| `DATA_DIRECTORY` | Directory to save data files | ./data |
| `START_DATE` | Start date for data range (YYYY-MM-DD) | 7 days ago |
| `END_DATE` | End date for data range (YYYY-MM-DD) | today |

## Usage

### Running the application:

The application automatically loads configuration from the `.env` file:

```bash
./oura-stats
```

Or run directly with Go:

```bash
go run main.go
```

### Running with custom parameters (override .env):

You can override .env values by setting environment variables:

```bash
OURA_API_TOKEN=your_token \
FETCH_INTERVAL_MINUTES=30 \
START_DATE=2026-01-01 \
END_DATE=2026-01-07 \
./oura-stats
```

## Data Storage

Data is saved in the configured `DATA_DIRECTORY` (default: `./data`) with the following naming convention:

- `daily_activity_YYYY-MM-DD_HH-MM-SS.json` - Daily activity data
- `sleep_YYYY-MM-DD_HH-MM-SS.json` - Sleep data
- `heart_rate_YYYY-MM-DD_HH-MM-SS.json` - Heart rate data

Each file contains JSON data for the configured date range.

## Example Output

```
2026-01-07 10:00:00 - Starting Oura Stats Fetcher...
2026-01-07 10:00:00 - Configuration loaded:
  - Data directory: ./data
  - Fetch interval: 1h0m0s
  - Date range: 2026-01-01 to 2026-01-07
2026-01-07 10:00:01 - Fetching Oura data for period: 2026-01-01 to 2026-01-07
  - Fetching daily activity...
    ✓ Saved 7 daily activity records
  - Fetching sleep data...
    ✓ Saved 7 sleep records
  - Fetching heart rate data...
    ✓ Saved 150 heart rate records
2026-01-07 10:00:05 - Data fetch completed successfully!
2026-01-07 10:00:05 - Next fetch scheduled in 1h0m0s
```

## Stopping the Application

The application handles graceful shutdown. Press `Ctrl+C` to stop it:

```
^C
Shutting down gracefully...
```

## Project Structure

```
oura-stats/
├── config/          # Configuration management
│   └── config.go
├── oura/            # Oura API client
│   └── client.go
├── storage/         # Data persistence
│   └── storage.go
├── main.go          # Application entry point
├── .env.example     # Example environment configuration
├── .gitignore       # Git ignore rules
└── README.md        # This file
```

## API Endpoints Used

- `/v2/usercollection/daily_activity` - Daily activity data
- `/v2/usercollection/sleep` - Sleep sessions data
- `/v2/usercollection/heartrate` - Heart rate data

## License

MIT
