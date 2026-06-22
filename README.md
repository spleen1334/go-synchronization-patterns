# Go Synchronization Patterns — Learning Project

This is a small Go/Golang learning project that requests several web pages concurrently, counts occurrences of a target word, and aggregates results in the main goroutine. It is based on a synchronization-patterns article and is not production scraping software.

Reference: <https://code-pilot.me/synchronization-patterns-in-go>

## Learning Goals

- Start one goroutine per unit of work.
- Send successful results and errors through separate channels.
- Use `select` to coordinate results, errors, and interrupt signals.
- Aggregate concurrent work safely in one goroutine.

## Tech Stack

- Go / Golang `1.20`
- Standard library only: `net/http`, `os/signal`, channels, goroutines

## Application Domain

The demo fetches a small list of URLs and counts how often the word `the` appears in the response bodies.

## Running Locally

```bash
go run .
```

The program prints per-page counts and a final total after all workers finish. Press `Ctrl+C` to stop early and print the current total.

## Tests

No tests are included. Validate with:

```bash
go test ./...
```

## Configuration / Secrets

No configuration or secrets are required.

## Notes For Future Study

- Add tests with `httptest.Server`.
- Add context cancellation for all workers.
- Limit concurrency with a worker pool.
- Make the target word and URLs configurable.

## Git / Remote Publishing

- Intended GitHub repository: `spleen1334/go-synchronization-patterns`.

## Suggested GitHub Topics

- go
- golang
- learning-project
- concurrency
- goroutines
- channels
- select
- synchronization
- http-client

## Status

- Personal learning demo.
- Small concurrency/synchronization example.
- Not production-ready.
