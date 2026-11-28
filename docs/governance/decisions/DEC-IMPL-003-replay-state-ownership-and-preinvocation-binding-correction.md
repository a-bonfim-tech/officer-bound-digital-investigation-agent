# DEC-IMPL-003 — Replay-State Ownership and Pre-Invocation Binding Correction

| Field | Value |
|---|---|
| Decision ID | `DEC-IMPL-003` |
| Decision Type | `BOUNDED_IMPLEMENTATION_CORRECTIVE_CHANGE` |
| Decision Revision | `R1` |
| Status | `Effective` |
| Proposal Date | `2026-11-28` |
| Ratification Date | `2026-11-28` |
| Accountable Human | André Luiz Vieira Bonfim |
| Pre-Change Reference HEAD | `ee97ad3fe2f0b6931f731de3f4a113068c6f0c27` |
| Scope | `ADR_0001_BOUNDED_SYNTHETIC_REFERENCE_SLICE` |
| Authority relied on | `DEC-IMPL-001` authorized source scope (replay lifecycle, authorization evaluator, exact ALLOW gate, connector-result validation) |

## Human Disposition

André Luiz Vieira Bonfim, acting as Accountable Human, ratified this record on 2026-11-28 (R1), including the implementation choice below. The R0 text proposed corrective implementation changes that bring the reference engine into conformance with the retained security data contracts (`OBDIA-CONTRACT-RS-001` version `2.0.0`). They do not change any contract, invariant, ADR, toolchain profile or authorization boundary, and they do not expand `DEC-IMPL-001`. Ratification satisfies `IMP-REQ-205`. The open findings O1–O4 are not decided by this record.

```text
decision_id=DEC-IMPL-003
decision_type=BOUNDED_IMPLEMENTATION_CORRECTIVE_CHANGE
decision_revision=R1
status=Effective
DEC_IMPL_003_HUMAN_DISPOSITION=RATIFIED
ratification_date=2026-11-28
open_findings_O1_to_O4_decided=false
proposal_date=2026-11-28
accountable_human=André Luiz Vieira Bonfim
pre_change_reference_head=ee97ad3fe2f0b6931f731de3f4a113068c6f0c27
scope=ADR_0001_BOUNDED_SYNTHETIC_REFERENCE_SLICE
contract_changed=false
invariant_changed=false
toolchain_changed=false
dec_impl_001_scope_expanded=false
```

## Defects Corrected

Each defect was reproduced by a probe test before the change. The regression tests named below fail on `ee97ad3` and pass after the change.

| ID | Defect at `ee97ad3` | Contract reference | Correction | Regression test |
|---|---|---|---|---|
| D1 | A denied execution transitioned the replay record of its `request_id` whenever a grant was present, even if it had not reserved that record. A replay, or a request rejected before reservation, rewrote another execution's record to `DENIED`; an in-flight original could finish `ALLOW` with evidence while its record read `DENIED`. | Replay lifecycle; I-06, I-11 | Only the execution that reserved a `request_id` transitions its record. | `TestReplayOfReservedRequestDoesNotMutateOriginalRecord`, `TestPreReservationFailureDoesNotMutateExistingRecord`, `TestReplayDuringConnectorCallLeavesOriginalCompleted` |
| D2 | Replay transitions ignored errors. A failed `CONNECTOR_INVOKED` transition still reached the connector; a failed `COMPLETED` transition still returned `ALLOW`. Failures after a connector call were recorded as `DENIED`. | I-01, I-03, I-11, I-12 | A failed `CONNECTOR_INVOKED` transition denies with zero connector calls. A failed post-call transition denies without result or evidence. Post-call failures are recorded as `RESULT_REJECTED` or `INDETERMINATE_OUTCOME`, never `DENIED`. `Transition` now fails closed when the store is unavailable. | `TestConnectorInvokedTransitionFailureFailsClosed`, `TestCompletedTransitionFailureNeverReturnsAllow` |
| D3 | `evidence_id` was validated only after the connector call; `audit_event_id` was never validated. | I-03; invalid identifiers reject before policy evaluation | `decision_id`, `evidence_id` and `audit_event_id` are validated before reservation. | `TestInvalidCallerIdentifiersRejectBeforeConnector` |
| D4 | `ConnectorRequest.decision_id` was not compared with the evaluated decision. | "Every ALLOW binds … It is not transferable." | The request must carry the evaluated `decision_id`; otherwise `DENY`, zero connector calls. | `TestRequestBoundToEvaluatedDecision` |

Two further tests guard behaviour that was already correct and must stay so: `TestRejectedResultIsNeverRecordedAsDenied` and `TestConcurrentSameRequestExecutesAtMostOnce` (32 concurrent executions of one `request_id` produce exactly one connector call).

## Implementation Choice Requiring Ratification

When evidence-envelope validation fails after a connector call, the record moves to `INDETERMINATE_OUTCOME`. The contract defines the closed replay states but does not name the state for this case. With D3 corrected, the path is no longer reachable through invalid caller identifiers; it remains as defence in depth.

## Open Findings Not Changed Here

These findings change contract-level behaviour or evidence bytes and therefore need a separate decision:

| ID | Finding | Why not changed |
|---|---|---|
| O1 | The four success audit events share one `audit_event_id`, although the identifier table defines audit event IDs as global and append-only. | Needs a governed rule for deriving or supplying distinct IDs; changes the `FlowInput` interface. |
| O2 | After a connector call, a rejected result returns `Decision=DENY` while one connector call occurred; I-03 reads "DENY implies zero connector calls". | Needs a decision on the outcome value after invocation (vector CV-017 states `NO_FOLLOW_UP_NO_VALID_EVIDENCE`). |
| O3 | The case-scoped replay record is updated in place; the contract describes it as append-only. | Needs an append-only history design. |
| O4 | `digestStrings` (result and provenance digests) has no domain separation, unlike `IntegrityDigest`. | Changes evidence bytes and digests. |

## Validation and Evidence Boundary

The exact Go 1.26.5 toolchain could not be downloaded in the proposing session (egress policy denied `go.dev` and `dl.google.com`). Authoritative validation of this change is the `bounded-reference-slice` GitHub Actions workflow on the exact toolchain. Local Go 1.24.7 runs in a disposable copy are not validation evidence. The retained evidence manifest (subject commit `72bf0dbe…`) is not modified and does not describe this change (`IMP-REQ-207`).

## Rollback

Revert the merge commit of this change. No data migration is involved.
