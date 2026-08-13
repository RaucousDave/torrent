# torrent

`torrent` is a small Go CLI for running concurrent HTTP load tests against
an API endpoint. It supports GET and POST workloads, records latency, time to
first byte (TTFB), response status, and response size, and can export an
indented JSON summary.

torrent uses [Cobra](https://github.com/spf13/cobra) for the command-line
interface.

## Requirements

- Go 1.26.2 or newer, as declared in `go.mod`
- A reachable HTTP or HTTPS endpoint

## Installation

Install the latest release binary:

```bash
go install github.com/RaucousDave/torrent@latest
```

Run the tool directly from the repository:

```bash
go run . --help
```

Build a standalone binary:

```bash
go build -o torrent .
```

On Windows, the output can be named `torrent.exe`:

```bash
go build -o torrent.exe .
```

To ship a release for other users, tag the repo and let GoReleaser publish the
artifacts:

```bash
git tag v0.1.0
git push origin v0.1.0
```

The workflow in `.github/workflows/release.yml` runs GoReleaser on tag push and
uploads the binaries to GitHub Releases.

## Usage

The CLI has two workload commands:

```bash
go run . get [flags]
go run . post [flags]
```

`--count` controls how many worker goroutines run concurrently. Each worker
loops until its `--duration` timeout expires, so the number of requests attempted
can be higher than the configured count.

### GET

Run 100 concurrent GET workers for 30 seconds and write a JSON summary:

```bash
go run . get \
  --url https://example.com/health \
  --count 100 \
  --duration 30s \
  --output-file results.json
```

### POST

Use a file as the request body for POST workers:

```bash
go run . post \
  --url https://example.com/api/items \
  --count 50 \
  --duration 30s \
  --body-file test/payload.json \
  --output-file post-results.json
```

The POST command sets `Content-Type: application/json` for every request. If
`--body-file` is omitted, POST requests are sent with an empty body.

### Output Files

If `--output-file` points to an existing file, the CLI asks whether to overwrite
it. Use `--force` to skip the prompt:

```bash
go run . get \
  --url https://example.com/health \
  --count 25 \
  --duration 10s \
  --output-file results.json \
  --force
```

If no output file is supplied, the summary is printed to stdout only.

## Flags

Both `get` and `post` support:

| Flag | Description | Default |
| --- | --- | --- |
| `-u, --url` | HTTP URL to request | empty |
| `-c, --count` | Number of concurrent workers | `1` |
| `-d, --duration` | How long each worker should run, using Go duration syntax such as `10s`, `1m`, or `500ms` | `30s` |
| `-o, --output-file` | JSON file for the exported summary | empty |
| `-f, --force` | Overwrite an existing output file without prompting | `false` |

`post` also supports:

| Flag | Description | Default |
| --- | --- | --- |
| `-b, --body-file` | Read the request body from this file | empty |

## Output

The CLI prints a human-readable summary containing:

- total configured workers;
- successful and failed request counts;
- minimum, mean, maximum, P50, P95, and P99 latency;
- minimum, mean, and maximum TTFB;
- minimum, mean, and maximum bytes received.

When `--output-file` is used, the CLI writes an indented JSON document with a
top-level `summary` object and a `requests` field.

Current export details:

- Durations are serialized as Go duration strings such as `110.7ms`.
- `summary.total_requests` is the configured worker count, not the total number
  of request attempts made during the duration window.
- `requests` is present in the export schema but is not currently populated.
- A request is counted as failed when request execution returns an error or when
  the response status code is `400`; other HTTP status codes are currently
  counted as successful.

Example summary shape:

```json
{
  "summary": {
    "total_requests": 100,
    "success": 2500,
    "failure": 0,
    "min_latency_ms": "95.3ms",
    "max_latency_ms": "210.8ms",
    "mean_latency_ms": "121.4ms",
    "p50_latency_ms": "118.9ms",
    "p95_latency_ms": "180.1ms",
    "p99_latency_ms": "205.6ms",
    "min_ttfb_ms": "90.2ms",
    "mean_ttfb_ms": "116.7ms",
    "max_ttfb_ms": "200.3ms",
    "min_bytes": 128,
    "mean_bytes": 128,
    "max_bytes": 128
  },
  "requests": null
}
```

## Architecture

torrent is split between the Cobra command layer and reusable functions:

```text
main.go
  -> cmd/
     -> root.go        Root command and process exit handling
     -> get.go         GET flags, worker loop, and result collection
     -> post.go        POST flags, body loading, worker loop, and collection

functions/
  -> fetch.go          HTTP execution and request measurements
  -> processResults.go Aggregation, logging, and JSON export
  -> calculate*.go     Duration, integer, and percentile statistics
  -> fileCheck.go      Interactive output-file collision handling

test/
  -> payload.json      Sample JSON body for POST requests
```

Execution flow:

1. A command reads flags and creates one shared `http.Client`.
2. The command starts `count` worker goroutines.
3. Each worker loops until its `duration` context expires.
4. Each request result is sent as a `functions.RequestMetric` through a buffered
   channel.
5. A `sync.WaitGroup` closes the results channel after all workers finish.
6. `functions.ProcessAndExportResults` aggregates successful metrics, prints the
   summary, and writes JSON when `--output-file` is provided.

## Development

Format, test, and vet the project with:

```bash
gofmt -w .
go test ./...
go vet ./...
```

Useful local checks:

```bash
go run . --help
go run . get --help
go run . post --help
```

The repository includes `test/payload.json` as a sample POST body.

## License

See [LICENSE](LICENSE).
