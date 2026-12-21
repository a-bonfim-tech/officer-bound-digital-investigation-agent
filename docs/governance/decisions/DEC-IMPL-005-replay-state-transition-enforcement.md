# DEC-IMPL-005 — Replay State Transition Enforcement

| Field | Value |
|---|---|
| Decision ID | DEC-IMPL-005 |
| Decision Type | BOUNDED_IMPLEMENTATION_CORRECTIVE_CHANGE |
| Decision Revision | R1 |
| Status | Effective |
| Ratification Date | 2026-12-21 |
| Accountable Human | André Luiz Vieira Bonfim |
| Pre-Change Reference HEAD | `484d345499152f34bf0207f4a0242d20acdc2f15` |
| Scope | ADR_0001_BOUNDED_SYNTHETIC_REFERENCE_SLICE |

## Human Disposition

The Accountable Human approved Phase 1 of Alternative A of [PROP-O3](proposals/PROP-O3-append-only-replay-lifecycle.md) with the response “Eu aprovo.” to the explicit proposed authorization, recorded in [issue #57](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/57#issuecomment-7919050233). This authorizes implementation, not completion or production readiness.

## Authorized correction

Enforce the following closed transition relation atomically within ReservationStore.Transition:

| Source | Allowed destination |
|---|---|
| RESERVED | DENIED, CONNECTOR_INVOKED |
| CONNECTOR_INVOKED | RESULT_REJECTED, COMPLETED, INDETERMINATE_OUTCOME |
| All other states | None |

Reject all other transitions with INTERNAL_INVARIANT_FAILURE when storage is available and the record exists, preserving the existing record. Preserve existing storage error handling, global request reservation, case isolation, ownership, fail-closed behavior and single-instant evaluation under DEC-IMPL-003 and DEC-IMPL-004.

No contract, invariant, schema, public interface, ADR, toolchain or retained evidence changes are authorized. Append-only history (O3.2) remains unresolved and outside scope, as do O1, O2 and O4.

## Evidence and validation

Local synthetic exploratory testing on the reference HEAD with Go 1.26.5 macOS ARM64 reproduced seven prohibited transitions with zero connector calls. The existing suite passed before the probe. Reported local SHA-256 values (original bytes not independently retrieved):

- Test source: `fe3fa7a033b272aea6b46daca6b195fc603c2cdd1fbb7dce13840272793c74ea`
- Execution log: `d22ab6fbca5184f61f7100767b07de261a16fefc36ccb3d81bf0e7313482dbf6`
- Environment: `371f37a611701a1a4fc6389ed90f0861028cfc8ad16d0d779865ce2116468b0d`

Required regression coverage: all 36 known-state pairs (five accepted, 31 rejected), unknown destination states, unchanged records on rejection, terminal immutability, global reservation and case isolation, existing storage failure, concurrency and temporal regression tests. Authoritative validation is the bounded-reference-slice CI workflow on the exact toolchain. Record new evidence without replacing prior records. External exploitability and production impact are not established.

## Delivery and rollback

Use the dedicated branch and a pull request linked to issue #57. Validate before merge. If rollback is required, revert the corrective merge and record the reopened finding. No schema migration is authorized.
