# PROP-O1 — Distinct Audit Event Identifiers

| Field | Value |
|---|---|
| Status | `Proposed — not effective` |
| Date | 2026-11-28 |
| Finding | O1 (`DEC-IMPL-003`) |
| Decision owner | André Luiz Vieira Bonfim (Accountable Human) |

## Finding

A successful flow emits four audit events (`AUTHORIZATION_ALLOWED`, `CONNECTOR_INVOKED`, `OPERATION_COMPLETED`, `EVIDENCE_CREATED`). All four carry the single caller-supplied `audit_event_id`.

## Affected contract clauses

- Identifier table, row "Audit event": prefix `evt_`, generation authority "Audit producer", uniqueness "Global; append-only" (contract line 88).
- "Identifiers are … immutable … They are not reused after terminal lifecycle states." (line 75)
- `AuditEvent` is `PERSISTED_AS_EVIDENCE` (line 130).

Four persisted records with one identifier contradict global uniqueness.

## Implementation and tests

- `internal/referenceslice/engine.go`: `successAudits` copies `in.AuditEventID` into every event; `denialAudit` emits one event.
- `FlowInput.AuditEventID` is the only audit identifier input.
- No test checks audit-ID uniqueness. `TestAC01AC14AC15AC16ValidFlowEvidenceAndAudit` checks only case and request binding.

## Implications

An audit consumer that keys events by `audit_event_id` keeps one event and drops three. Evidence of `CONNECTOR_INVOKED` and `EVIDENCE_CREATED` cannot be referenced individually.

## Alternatives

| Option | Description | Compatibility |
|---|---|---|
| A | Caller supplies one identifier per event (`FlowInput.AuditEventIDs`, exactly 4 for success and 1 for denial). | Breaking `FlowInput` change; every caller and test fixture changes. |
| B | The engine, as audit producer, derives each event ID: `evt_` + first 32 lowercase hex of SHA-256(`"OBDIA-AUDIT-ID"` ‖ 0x00 ‖ base `audit_event_id` ‖ 0x00 ‖ `event_type`). The denial path keeps the base ID. | No interface change. Success-event IDs change; no retained evidence or golden vector contains them. |
| C | Emit one terminal success event per flow. | Changes the audit vocabulary semantics and loses event granularity; contract change. |

**Recommendation:** B. It keeps the interface, stays deterministic and makes the engine the generation authority the table already names.

## Acceptance criteria

1. Every audit event of one flow has a distinct, valid `evt_` identifier.
2. Identifiers are identical across repeated runs with identical input.
3. Two flows with distinct base IDs share no audit identifier.
4. Every emitted `AuditEvent` passes `ValidateGovernedObject`.

## Required regression tests

- Uniqueness within a success flow (fails today: 4 events, 1 distinct ID).
- Determinism across two executions in fresh engines.
- Cross-flow distinctness.
- Schema validation of each emitted event.

## Subsequent governance disposition

On 2026-12-21, the Accountable Human ratified Alternative B2
through DEC-IMPL-006 and Issue #59.

- [DEC-IMPL-006](../DEC-IMPL-006-distinct-audit-event-identifiers.md)
- [Tracking issue #59](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/59)

The original alternatives, recommendation and acceptance
criteria above are retained as historical proposal content.

The effective implementation requirements are those of
DEC-IMPL-006, the 20 acceptance criteria in Issue #59 and
the authorized complementary dispositions.

The original deterministic derivation proposal is not the
ratified B2 implementation.

Alternative B2 was validated and integrated into main
through PR #60 on 2026-12-21 at 21:17:00 UTC.

The conditional Accountable Human merge authorization
is recorded in Issue #59, comment 7926777312.

The integrated implementation remains restricted to the
bounded synthetic reference slice.

Production authorization and definitive residual risk
acceptance have not been granted.
