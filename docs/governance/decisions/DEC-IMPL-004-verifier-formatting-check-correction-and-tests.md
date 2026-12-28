# DEC-IMPL-004 — Verifier Formatting-Check Correction and Tests

| Field | Value |
|---|---|
| Decision ID | `DEC-IMPL-004` |
| Decision Type | `BOUNDED_IMPLEMENTATION_CORRECTIVE_CHANGE` |
| Decision Revision | `R0` |
| Status | `Proposed — awaiting Accountable Human ratification` |
| Proposal Date | `2026-11-28` |
| Accountable Human | André Luiz Vieira Bonfim |
| Pre-Change Reference HEAD | `578b4a12ef4a0d86b3142997a24faf68f3c75802` |
| Scope | `ADR_0001_BOUNDED_SYNTHETIC_REFERENCE_SLICE` — offline verifier `cmd/verify` |

## Proposed Disposition

This record proposes one corrective change to `cmd/verify` and its first automated tests. The verifier keeps its declared scope: exact Go 1.26.5 toolchain identity, `gofmt -d cmd internal`, `go vet ./...` and `go test -count=1 ./...`, with module and network resolution disabled. It does not start verifying retained evidence files. No contract, invariant, ADR, toolchain profile or CI workflow changes. Per `IMP-REQ-205`, the change takes effect only after the Accountable Human ratifies this record.

```text
decision_id=DEC-IMPL-004
decision_type=BOUNDED_IMPLEMENTATION_CORRECTIVE_CHANGE
decision_revision=R0
status=PROPOSED
proposal_date=2026-11-28
accountable_human=André Luiz Vieira Bonfim
pre_change_reference_head=578b4a12ef4a0d86b3142997a24faf68f3c75802
verifier_scope_changed=false
contract_changed=false
workflow_changed=false
```

## Defect

At `578b4a1`, the verifier treated formatting as passed whenever `gofmt -d` exited 0. With Go 1.24.7, `gofmt -d` prints a diff and exits 0 for an unformatted file, so `go run ./cmd/verify all` would accept unformatted code. The CI workflow is not affected: it checks `test -z "$(gofmt -l .)"` separately. The exit status of Go 1.26.5 `gofmt -d` was not observed in the proposing session (the exact toolchain could not be downloaded); the correction does not depend on it.

## Correction

- Any output of `gofmt -d` is a formatting failure; the diff is written to standard output and the verifier exits 1 with `verification failed: gofmt`.
- `main` delegates to `run(args, getenv, defaultGOROOT, stdout, stderr)` so the verifier can be tested. Messages and exit codes are unchanged: 2 for usage and path errors, 1 for toolchain and step failures, 0 on success.

## Tests (`cmd/verify/main_test.go`, 14 tests)

A fake `GOROOT` of POSIX shell scripts records every call and its environment. Covered: valid verification and step order with the locked environment; malformed arguments; relative tool paths; `go` and `gofmt` from different roots; missing toolchain; default `GOROOT`; wrong versions (`go1.26.4`, `go1.26.50`, `go1.27.0`, `devel`); unformatted code with `gofmt` exit 0; `gofmt` error; `go vet` failure stopping before tests; `go test` failure; deterministic output; and the real `gofmt` of the toolchain running the tests against an unformatted file (Go 1.26.5 in CI).

`TestUnformattedCodeFailsEvenWhenGofmtExitsZero` and `TestRealGofmtUnformattedFileFails` fail when the old exit-code-only logic is restored and pass with the correction (local Go 1.24.7, disposable copy).

## Not Covered, by Scope

"Invalid evidence", "missing artifacts" and "integrity mismatches" for evidence files are outside the verifier's declared scope. The tests cover the verifier's own equivalents: missing toolchain binary, wrong toolchain identity and inconsistent tool pairing.

## Rollback

Revert the merge commit of this change.
