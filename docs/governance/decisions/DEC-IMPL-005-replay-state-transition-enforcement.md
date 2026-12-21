# DEC-IMPL-005 — Replay State Transition Enforcement

| Field | Value |
|---|---|
| Decision ID | DEC-IMPL-005 |
| Decision Type | BOUNDED_IMPLEMENTATION_CORRECTIVE_CHANGE |
| Decision Revision | R2 |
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

## Revision R2 — Complementary fault-injection precedence correction

Ratified 2026-12-21 by the Accountable Human in [issue #57](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/57#issuecomment-7919757055). R1 remains the historical baseline ([original decision](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/blob/2a0d6c88ae42f4d93663bdbf9063f86771b3d23a/docs/governance/decisions/DEC-IMPL-005-replay-state-transition-enforcement.md)); its transition relation and scope constraints remain effective.

Pre-change reference for R2: `8fff07d8e2f612aa18adc36a39a6fd397cc0f71d`.

Alternative B authorizes moving artificial persistent fault injection after existing availability, record lookup and permitted-transition validation, all under the existing mutex. Persistent injection must still return STORAGE_FAILURE without updating the record for a permitted connector transition; existing unavailability must still fail closed. Preserve the point-failure mechanism, global reservation, case isolation, ownership and single-instant evaluation. No other behavior changes are authorized.

Local synthetic probe reported DENIED, available=false, STORAGE_FAILURE and zero connector calls for a prohibited transition with persistent injection enabled. Reported SHA-256 identifiers (original bytes not independently retrieved):

- Probe source: `2efe027a0f911ca13fd327e03986aff46c99a1d71af2deeb5191de6f36e89e28`
- Execution log: `e90b589df5a4351a9e07b23c3a56cb8c753c6e81d7f500034df0ea69bae0c4c5`
- Environment: `59368425b553154ca9877a05754f1f45c86261436278c76ff0aa2ff0c91d57f3`

Acceptance: permanent regression coverage for prohibited transitions with injection enabled, unchanged records and availability, legitimate persistent and point failures, already unavailable storage, and existing 48-case matrix and DEC-IMPL-003/004 tests. Run gofmt, go vet, full tests, race detector and official CI on the revised head. Preserve prior evidence and record new results. External exploitability and production impact are not established. Merge authorization remains separate.
