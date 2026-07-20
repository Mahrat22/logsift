# logsift

A fast command-line log analysis tool. Point it at a plain-text log, a
JSON-lines log, or a stream from stdin, and filter, search, and summarize it
without loading the whole file into memory.

```
$ logsift filter --level error,warn examples/sample.log
2024-03-15T09:00:24Z [WARN ] connection pool at 80% capacity (40/50)
2024-03-15T09:00:45Z [ERROR] request 1004 GET /api/users failed: timeout after 5000ms
2024-03-15T09:01:03Z [WARN ] connection pool at 88% capacity (44/50)
...
```

## Features

- **Filter** log lines by severity level, a time range, and/or a regex or
  substring match on the message.
- **Summarize** a log into level counts, the time range it covers, the top N
  most frequent message signatures, and an overall lines-per-minute rate.
- **Tail** a file the way `tail -f` does, applying the same filters live as
  new lines are appended, with correct handling of file truncation/rotation.
- **Auto-detects** plain-text vs. JSON-lines format on a per-line basis, so a
  file that mixes both (or has a handful of malformed lines) is still handled
  gracefully instead of aborting.
- **Streams** everything line-by-line with a bounded buffer, so runtime and
  memory use stay flat regardless of file size.
- **Composes with pipes**: every command reads from stdin when no file
  argument is given, so `logsift` fits naturally into existing shell
  pipelines.
- Colorized output by severity (red for error, yellow for warn, and so on),
  with `--no-color` and automatic detection of non-terminal (piped) output.

## Installation

### go install

```
go install github.com/Mahrat22/logsift@latest
```

This places a `logsift` binary in `$(go env GOPATH)/bin` (make sure that's on
your `PATH`).

### Prebuilt binaries

Prebuilt binaries for Linux, macOS, and Windows (amd64 and arm64) are
published on the [Releases](https://github.com/Mahrat22/logsift/releases)
page for every tagged version, built via [GoReleaser](https://goreleaser.com).

### From source

```
git clone https://github.com/Mahrat22/logsift.git
cd logsift
go build -o logsift .
```

Requires Go 1.21 or newer.

## Usage

The examples below run against the fixture files checked into
[`examples/`](examples/): [`sample.log`](examples/sample.log) (plain text)
and [`sample.jsonl`](examples/sample.jsonl) (JSON-lines), so you can
reproduce every one of them locally after cloning the repo.

### `logsift filter`

Filter log lines by level, time range, and/or a message pattern. Works on
both plain-text and JSON-lines logs; format is auto-detected per line unless
`--format` forces one.

```
$ logsift filter --level error,warn examples/sample.log
2024-03-15T09:00:24Z [WARN ] connection pool at 80% capacity (40/50)
2024-03-15T09:00:45Z [ERROR] request 1004 GET /api/users failed: timeout after 5000ms
2024-03-15T09:01:03Z [WARN ] connection pool at 88% capacity (44/50)
2024-03-15T09:01:10Z [ERROR] request 1006 POST /api/payments failed: timeout after 5000ms
2024-03-15T09:01:47Z [ERROR] request 1008 GET /api/orders failed: timeout after 5000ms
2024-03-15T09:02:33Z [WARN ] slow query detected: SELECT * FROM orders took 812ms
2024-03-15T09:02:41Z [ERROR] request 1010 GET /api/users failed: connection refused
2024-03-15T09:03:29Z [ERROR] request 1013 GET /api/users failed: connection refused
2024-03-15T09:03:44Z [WARN ] connection pool at 92% capacity (46/50)
2024-03-15T09:04:19Z [ERROR] request 1015 POST /api/payments failed: timeout after 5000ms
```

Match a regular expression against the message, on the JSON-lines fixture:

```
$ logsift filter --match 'timeout after \d+ms' examples/sample.jsonl
2024-03-15T09:00:47Z [ERROR] GET /api/users failed: timeout after 5000ms
2024-03-15T09:01:15Z [ERROR] POST /api/payments failed: timeout after 5000ms
2024-03-15T09:02:01Z [ERROR] GET /api/orders failed: timeout after 5000ms
2024-03-15T09:03:41Z [ERROR] POST /api/payments failed: timeout after 5000ms
```

Restrict to a time window (timestamps without an explicit zone are
interpreted in your local timezone; use an RFC 3339 timestamp with `Z` or an
offset, as below, for an unambiguous UTC window):

```
$ logsift filter --since "2024-03-15T09:03:00Z" --until "2024-03-15T09:04:00Z" examples/sample.log
2024-03-15T09:03:12Z [INFO ] request 1012 GET /api/orders completed in 33ms
2024-03-15T09:03:29Z [ERROR] request 1013 GET /api/users failed: connection refused
2024-03-15T09:03:44Z [WARN ] connection pool at 92% capacity (46/50)
```

Just the count, for scripting (`--count` / `-c`):

```
$ logsift filter --level error --count examples/sample.log
6
```

Invert a match, like `grep -v` (`--invert` / `-v`), and compose with pipes:

```
$ cat examples/sample.log | logsift filter --level error,warn,info,debug,fatal --invert --no-color
worker-3 restarting after unhandled panic in job queue processor
```

That last example is deliberately picking out the one line in the fixture
with no recognizable level marker, to show that unstructured lines aren't
silently dropped.

### `logsift stats`

Summarize a log file: counts by level, the time range it covers, the top N
most frequent message signatures, and the overall throughput.

```
$ logsift stats examples/sample.log
Log summary
  Lines read:      29
  Lines matched:   29

Counts by level
  fatal     1
  error     6
  warn      4
  info      15
  debug     2
  unknown   1

Time range
  Earliest:        2024-03-15T09:00:01Z
  Latest:          2024-03-15T09:05:04Z
  Span:            5m3s
  Lines/minute:    5.74

Top 10 message signatures
   1. (4x) request 1002 GET /api/orders completed in 37ms
   2. (4x) request 1001 GET /api/users completed in 42ms
   3. (3x) connection pool at 80% capacity (40/50)
   4. (2x) cache warmed for key "product_catalog"
   5. (2x) request 1010 GET /api/users failed: connection refused
   6. (2x) request 1003 POST /api/orders completed in 118ms
   7. (2x) request 1006 POST /api/payments failed: timeout after 5000ms
   8. (1x) connected to database at db.internal:5432
   9. (1x) database connection pool exhausted, shutting down
  10. (1x) garbage collection completed in 12ms, freed 4MB
```

Note how message signatures group requests with different IDs and timings
together (`request 1002 ... in 37ms` and `request 1005 ... in 29ms` both fold
into the same "request # GET /api/orders completed in #ms" signature) — see
[Design decisions](#design-decisions) for how that works.

The same `--level`/`--since`/`--until`/`--match` flags as `filter` narrow the
summary to a subset of the log first:

```
$ logsift stats --top 5 examples/sample.jsonl
Log summary
  Lines read:      21
  Lines matched:   21

Counts by level
  fatal     1
  error     6
  warn      3
  info      9
  debug     1
  unknown   1

Time range
  Earliest:        2024-03-15T09:00:00Z
  Latest:          2024-03-15T09:04:16Z
  Span:            4m16s
  Lines/minute:    4.92

Top 5 message signatures
   1. (2x) GET /api/orders completed
   2. (2x) GET /api/users completed
   3. (2x) GET /api/users failed: connection refused
   4. (2x) POST /api/orders completed
   5. (2x) POST /api/payments failed: timeout after 5000ms
```

### `logsift tail`

Follow a file like `tail -f`, applying the same filters live as new lines are
appended. Detects truncation/rotation and resumes cleanly from the new
content.

```
$ logsift tail --level error app.log
2024-03-15T09:10:02Z [ERROR] disk write failed: no space left on device
2024-03-15T09:11:47Z [ERROR] request 2231 GET /api/users failed: timeout after 5000ms
```

By default it prints the last 10 existing lines before following (like real
`tail -f`); use `--lines 0` to start strictly at the end of the file. Two
flags make it script/demo-friendly instead of running forever:

```
# Stop automatically after 20 matching lines
$ logsift tail --max-lines 20 app.log

# Stop automatically after 30 seconds
$ logsift tail --for 30s app.log
```

Otherwise it runs until interrupted with Ctrl+C.

### Global flags

`--no-color` disables colorized output; `--color` forces it on even when
stdout isn't a terminal (colorized output is otherwise automatically
disabled when piping to a file or another command). Run `logsift --help` or
`logsift <command> --help` for the full flag reference.

## Project structure

```
logsift/
├── main.go                  # entry point, delegates to cmd.Execute
├── cmd/                     # Cobra CLI layer: flag parsing, wiring, output formatting
│   ├── root.go              #   root command, --no-color/--color
│   ├── filter.go            #   `logsift filter`
│   ├── stats.go             #   `logsift stats`
│   ├── tail.go              #   `logsift tail`
│   ├── input.go             #   file/stdin input handling
│   ├── output.go            #   entry -> colorized text formatting
│   └── timeflag.go          #   --since/--until/--format flag parsing
├── internal/
│   ├── parser/              # plain-text & JSON-lines parsing, format auto-detection
│   ├── filter/               # level/time/regex match criteria
│   ├── stats/                # level counts, time range, message-signature aggregation
│   └── watch/                 # tail -f style file following (polling + fsnotify)
├── examples/                 # sample fixture logs referenced by this README
└── .github/workflows/        # CI (build/vet/lint/test) and release (GoReleaser)
```

The CLI layer (`cmd/`) is deliberately thin: it parses flags, opens input,
and prints. All of the actual logic — parsing, filtering, aggregating,
following — lives in `internal/` and has no dependency on Cobra or on
stdout, so it's tested directly rather than through the CLI.

## Testing

```
go test ./... -cover
```

This runs:

- Unit tests for `internal/parser` (both formats, malformed-line handling,
  CRLF handling, alternate field names, Unix-epoch timestamps, ...).
- Unit tests for `internal/filter` (level/time/regex matching, boundary
  conditions, invalid input errors).
- Unit tests for `internal/stats` (level counts, time range, rate
  calculation, message-signature grouping).
- Unit tests for `internal/watch` (appended lines, initial trailing lines,
  partial-line buffering, truncation/rotation handling).
- Unit tests for `internal/colorize` and the `cmd` package's pure-logic
  helpers (flag parsing, input handling, output formatting).
- An integration test (`main_test.go`) that builds the real binary and runs
  it as a subprocess against the fixtures in `examples/`, asserting on its
  actual stdout, exit codes, and stderr — including a live `tail` run against
  a file it appends to during the test.

Lint and vet:

```
go vet ./...
golangci-lint run ./...
```

## Design decisions

**Why streaming parsing.** Every command reads its input with a
`bufio.Scanner` (a bounded 1 MiB per-line buffer) and processes one line at a
time rather than loading the file into memory. `logsift stats` on a
multi-gigabyte log uses the same small, constant memory footprint as it does
on a 10-line file; `logsift tail` only ever needs to look at the bytes
appended since the last poll.

**Why Cobra.** It's the de facto standard for non-trivial Go CLIs (used by
kubectl, hugo, gh, and most of the Go CLI ecosystem), gives consistent
`--help` output, flag shorthand, and subcommand structure for free, and
keeps the CLI layer declarative so it stays out of the way of the actual log
processing logic.

**How format auto-detection works.** Each line is checked independently: if
it's trimmed content starts with `{` and ends with `}` and parses as valid
JSON, it's treated as a JSON-lines entry and known field names
(`timestamp`/`time`/`ts`, `level`/`severity`, `message`/`msg`, and a few more
aliases of each) are extracted; otherwise it falls back to a plain-text
grammar that looks for a leading timestamp and an optional bracketed
(`[INFO]`), colon-terminated (`ERROR:`), or bare leading level word. If
either path doesn't yield a recognized level or timestamp, the raw line is
kept as-is rather than discarded — a single malformed or unexpected line
never aborts processing the rest of the file. This per-line detection (as
opposed to sniffing the first line of the file) is what lets `logsift`
handle real-world logs that mix formats or contain the occasional garbled
line.

**Why message signatures for `stats`.** Grouping raw messages verbatim would
mean that "request 1001 failed after 512ms" and "request 1002 failed after
980ms" count as two unrelated messages, even though they're the same
recurring event. `internal/stats` normalizes each message into a signature
by replacing UUIDs, hex addresses, quoted strings, and numbers with a
placeholder before counting, so the "top messages" report surfaces
structurally repeated patterns (like a specific timeout or error) instead of
a long tail of one-off strings.

**Why polling + fsnotify for `tail`.** `internal/watch` combines an
[fsnotify](https://github.com/fsnotify/fsnotify) watcher (near-instant
notification on platforms/filesystems that support it) with a periodic
poll as a fallback and safety net. Either signal simply triggers "check the
file for new bytes," using identical read logic either way — so behavior is
deterministic regardless of which one fires first, and file rotation (where
a log is truncated or replaced out from under the open file handle) is
still caught promptly even on filesystems where fsnotify misses it.

## License

MIT — see [LICENSE](LICENSE).
