# DEC-IMPL-004 — Single-Instant Time Evaluation

| Field | Value |
|---|---|
| Decision ID | `DEC-IMPL-004` |
| Decision Type | `BOUNDED_IMPLEMENTATION_CORRECTIVE_CHANGE` |
| Decision Revision | `R1` |
| Status | `Effective` |
| Proposal Date | `2026-11-28` |
| Ratification Date | `2026-12-21` |
| Accountable Human | André Luiz Vieira Bonfim |
| Pre-Change Reference HEAD | `24c792e8fc6e8e1bdf7e8bd04114ffe8ac3936ff` |
| Scope | `ADR_0001_BOUNDED_SYNTHETIC_REFERENCE_SLICE` |
| Authority relied on | DEC-IMPL-001; explicit human approval in issue #55 |

## Human Disposition

Alternative A of [PROP-X1](proposals/PROP-X1-single-instant-time-evaluation.md) was explicitly approved by the Accountable Human on 2026-12-21, as recorded [in issue #55](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/55#issuecomment-7917839681). This ratifies the bounded corrective change, not its completion or production readiness.

## Authorized implementation

Read the injected clock exactly once per execution, canonicalize to UTC fixed milliseconds, require the context evaluation timestamp to match, and evaluate grant and delegation validity against that same canonical instant. Use the same timestamp for decision, evidence and audit records. Preserve existing fail-closed behavior, contracts, invariants, ADRs, schemas, interfaces, toolchain and DEC-IMPL-001 scope. O1–O4 remain undecided by this record.

## Evidence and validation boundary

The local exploratory reproduction on the reference HEAD used Go 1.26.5 on macOS ARM64, synthetic inputs and a mock connector. Existing tests passed; the X1 probe failed as expected. The following SHA-256 values were reported by the Accountable Human's local terminal; the files are retained locally and have not been independently retrieved:

- Probe log: `7904f52127c71e106cf4ae073c03554645ac962c1ae08058a62668316b3d8f6c`
- Probe source: `ea25dc4a5baf0d672cde4ac2c2e674776bf1174fb7ff9473b495684b12c4b800`

Required regression coverage: backward and forward clock changes across expiry, sub-millisecond precision, single clock reading, consistent timestamps, and grant/delegation validity boundaries. Expired authorization must deny with zero connector calls. Existing tests must pass. Authoritative validation remains the bounded-reference-slice CI workflow on the exact toolchain. Retained evidence must not be replaced or modified. No post-change validation is claimed by this record.

## Delivery and rollback

Use a dedicated branch and pull request linked to issue #55. Successful validation is required before merge. If rollback is necessary, revert the corrective merge and record the reopened finding; no data migration is anticipated.
