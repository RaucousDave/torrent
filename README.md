# torrent

`torrent` is a small Go CLI for running concurrent HTTP load tests against
an API endpoint. It supports GET and POST workloads, records latency, time to
first byte (TTFB), response status, and response size, and can export an
indented JSON summary.

torrent uses [Cobra](https://github.com/spf13/cobra) for the command-line
interface.

## Requirements

- Go 1.26.2 or newer, as declared in `go.mod` only if installing with Go
- A reachable HTTP or HTTPS endpoint

## Download

Pre-built binaries for every supported platform are attached to each
[GitHub Release](https://github.com/RaucousDave/torrent/releases). No Go
toolchain required — just download, extract, and run.

### Install with a web request

Use this option when you want the released binary only, without cloning,
forking, downloading source code, or installing any build files.

#### Linux / macOS

```bash
tmpdir="$(mktemp -d)"
os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"

case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  arm64|aarch64) arch="arm64" ;;
  *) echo "Unsupported architecture: $arch" >&2; exit 1 ;;
esac

url="$(
  curl -fsSL https://api.github.com/repos/RaucousDave/torrent/releases/latest |
  sed -n "s/.*\"browser_download_url\": \"\\([^\"]*${os}_${arch}\\.tar\\.gz\\)\".*/\\1/p" |
  head -n 1
)"

curl -fsSL "$url" -o "$tmpdir/torrent.tar.gz"
tar -xzf "$tmpdir/torrent.tar.gz" -C "$tmpdir"
sudo install -m 0755 "$tmpdir/torrent" /usr/local/bin/torrent
torrent --help
```

#### Windows PowerShell

```powershell
$release = Invoke-RestMethod https://api.github.com/repos/RaucousDave/torrent/releases/latest
$asset = $release.assets | Where-Object { $_.name -match 'windows_amd64\.zip$' } | Select-Object -First 1
$zip = Join-Path $env:TEMP $asset.name
$dest = Join-Path $env:LOCALAPPDATA 'Programs\torrent'

Invoke-WebRequest $asset.browser_download_url -OutFile $zip
New-Item -ItemType Directory -Force -Path $dest | Out-Null
Expand-Archive $zip -DestinationPath $dest -Force

# Add to PATH
$currentPath = [Environment]::GetEnvironmentVariable("Path", [EnvironmentVariableTarget]::User)

if ($currentPath -notlike "*$dest*") {
    $newPath = "$currentPath;$dest"
    [Environment]::SetEnvironmentVariable("Path", $newPath, [EnvironmentVariableTarget]::User)
    $env:Path += ";$dest"
    Write-Host "Added $dest to PATH. Please restart your terminal for changes to take effect."
} else {
    Write-Host "$dest is already in PATH."
}

& "$dest\torrent.exe" --help
```

### Latest release — v1.0.0

| Platform | Architecture | Archive |
| --- | --- | --- |
| Linux | x86-64 (amd64) | `torrent_1.0.0_linux_amd64.tar.gz` |
| Linux | ARM64 | `torrent_1.0.0_linux_arm64.tar.gz` |
| macOS | x86-64 (Intel) | `torrent_1.0.0_darwin_amd64.tar.gz` |
| macOS | ARM64 (Apple Silicon) | `torrent_1.0.0_darwin_arm64.tar.gz` |
| Windows | x86-64 (amd64) | `torrent_1.0.0_windows_amd64.zip` |
| Windows | ARM64 | `torrent_1.0.0_windows_arm64.zip` |

Each archive contains the `torrent` binary (or `torrent.exe` on Windows),
the `LICENSE`, and this `README`.

A `checksums.txt` file is also attached to the release so you can verify
the integrity of any download.

#### Linux / macOS

```bash
# Replace <archive> with the filename for your platform
tar -xzf <archive>
chmod +x torrent
./torrent --help
```

To install system-wide:

```bash
sudo mv torrent /usr/local/bin/
torrent --help
```

#### Windows

Extract the `.zip` archive with File Explorer or PowerShell:

```powershell
Expand-Archive torrent_1.0.0_windows_amd64.zip -DestinationPath .
.\torrent.exe --help
```

## Installation from source

Install via `go install`:

```bash
go install github.com/RaucousDave/torrent@latest
```

Run directly from the repository without building:

```bash
go run . --help
```

Build a standalone binary:

```bash
go build -o torrent .
```

On Windows:

```bash
go build -o torrent.exe .
```

To publish a new release, tag the repo and push — GoReleaser handles the rest:

```bash
git tag v1.0.0
git push origin v1.0.0
```

The workflow in `.github/workflows/release.yml` runs GoReleaser on tag push and
uploads the binaries to GitHub Releases.

## Usage

The CLI has two workload commands:

```bash
torrent get [flags]
torrent post [flags]
```

> **Note:** If you are running from source without building a binary, replace
> `torrent` with `go run .` in all examples below:
> ```bash
> go run . get [flags]
> ```
> On Windows, the installed binary is `torrent.exe` — you can also add it to
> your `PATH` and call it as `torrent` from any directory.

`--count` controls how many worker goroutines run concurrently. Each worker
loops continuously — firing requests back-to-back — until its `--duration`
timeout expires, so the total number of requests attempted will typically be
much higher than `--count`.

### GET

Run 100 concurrent GET workers for 30 seconds and write a JSON summary:

```bash
torrent get \
  --url https://example.com/health \
  --count 100 \
  --duration 30s \
  --output-file results.json
```

### POST

Use a file as the request body for POST workers:

```bash
torrent post \
  --url https://example.com/api/items \
  --count 50 \
  --duration 30s \
  --body-file payload.json \
  --output-file post-results.json
```

The POST command sets `Content-Type: application/json` for every request. If
`--body-file` is omitted, POST requests are sent with an empty body.

### Output Files

If `--output-file` points to an existing file, the CLI asks whether to overwrite
it. Choosing **N** at that prompt causes the CLI to ask for a new filename
instead. Use `--force` to skip the prompt entirely and overwrite without
confirmation:

```bash
torrent get \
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

The CLI prints a human-readable summary to stdout containing:

- total configured workers;
- successful and failed request counts;
- minimum, mean, maximum, P50, P95, and P99 latency;
- minimum, mean, and maximum TTFB;
- minimum, mean, and maximum bytes received.

When `--output-file` is used, the CLI writes an indented JSON document with a
top-level `summary` object and a `requests` field.

Current export details:

- Durations are serialized as Go duration strings such as `110.7ms`.
- `summary.total_requests` is the configured worker count (`--count`), not the
  total number of request attempts made during the duration window.
- `requests` is present in the export schema but is not currently populated
  (it serializes as `null`).
- A request is counted as failed when request execution returns a transport
  error or when the response status code is `400`; all other HTTP status codes
  are counted as successful.
- TTFB is measured from the moment the request is sent until the response
  headers are received (before the body is fully read).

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
```

Execution flow:

1. A command reads flags and creates one shared `http.Client`.
2. The command starts `count` worker goroutines.
3. Each worker runs until its `duration` context expires, firing requests
   back-to-back in a tight loop.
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

## License

See [LICENSE](LICENSE).
