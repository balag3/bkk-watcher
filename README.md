# BKK Watcher

Lightweight, self-hosted dashboard for real-time Budapest public transport departures.

Built with Go (zero dependencies, single binary) using the [BKK FUTAR API](https://opendata.bkk.hu/data-sources).

## Features

- Real-time departure times with live prediction indicators
- Address search with autocomplete (via Nominatim/OpenStreetMap)
- Departures grouped by stop, displayed as cards
- Configurable radius and auto-refresh interval
- Search history saved in browser (localStorage)
- Collapsible header for a clean dashboard view
- Single binary, easy to self-host or run in Docker

## Quick Start

1. Get a free API key from [BKK OpenData](https://opendata.bkk.hu/)

2. Run:
```bash
BKK_API_KEY=your-key-here go run .
```

3. Open http://localhost:8080

## Docker

```bash
docker build -t bkk-watcher .
docker run -e BKK_API_KEY=your-key-here -p 8080:8080 bkk-watcher
```

## Configuration

All configuration is via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `BKK_API_KEY` | *(required)* | BKK FUTAR API key |
| `LISTEN_ADDR` | `:8080` | HTTP listen address |
| `DEFAULT_LAT` | `47.4979` | Default latitude (Budapest center) |
| `DEFAULT_LON` | `19.0402` | Default longitude |
| `DEFAULT_RADIUS` | `500` | Default search radius in meters |
| `REFRESH_SECONDS` | `30` | Auto-refresh interval |

See `.env.example` for a template.

## License

MIT
