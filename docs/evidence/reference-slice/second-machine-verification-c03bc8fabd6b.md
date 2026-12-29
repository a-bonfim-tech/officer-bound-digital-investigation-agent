# Second-Machine Verification — `c03bc8fa`

| Field | Value |
|---|---|
| Subject commit | `c03bc8fabd6b7effce307ecf56bf32ceb88a855e` |
| Started | 2026-12-28T22:23:46Z |
| Machine | Physical computer of the Accountable Human; Kali Linux, kernel `7.3.7+kali.3-amd64`, x86_64 |
| Toolchain | Go 1.26.5 linux/amd64 |
| Operator | André Luiz Vieira Bonfim |
| Classification | Supporting evidence; not an independent human review |

## Results

| Check | Result |
|---|---|
| `gofmt -l cmd internal` | No findings |
| `go vet ./...` | PASS |
| `go test -count=1 -race ./...` | PASS (`cmd/verify` has no test files) |
| O2, O4, F1, F2 and replay tests, 200 repetitions with the race detector | PASS, 106.341 s |
| `FuzzStrictRawJSON`, 30 minutes, 4 workers | PASS, 32,948,669 executions, no crash |

## Commands

```bash
export GOTOOLCHAIN=go1.26.5
"$(go env GOROOT)/bin/gofmt" -l cmd internal
go vet ./...
go test -count=1 -race ./...
go test -count=200 -race -run 'TestF1|TestF2|TestO2|TestO4|Replay' ./internal/referenceslice
go test ./internal/referenceslice -run '^$' -fuzz '^FuzzStrictRawJSON$' -fuzztime=30m
```

## Limits

- The fuzz test only detects crashes and hangs of the raw JSON validator. It does not check whether an input was wrongly accepted, and it does not exercise the authorization engine.
- The progress output shows intervals with no reported executions, mostly in the first three minutes. Their cause was not investigated.
- The commands and this record were prepared with AI assistance. The operator ran the commands and supplied the terminal output. The original output files remain with the operator; their hashes were not recorded.
- The machine and its operating system were not independently attested.
