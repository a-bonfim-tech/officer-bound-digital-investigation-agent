# PROP-O3 — Append-Only Replay Lifecycle

| Field | Value |
|---|---|
| Status | `Proposed — not effective` |
| Date | 2026-11-28 |
| Finding | O3 (`DEC-IMPL-003`) |
| Decision owner | André Luiz Vieira Bonfim (Accountable Human) |

## Finding

`ReservationStore.Transition` overwrites the `State` field of the case-scoped `ReplayRecord`. The transition history is lost. The store also accepts any target state from `RESERVED` or `CONNECTOR_INVOKED`, including `RESERVED → COMPLETED`, which skips the connector call (confirmed by a probe test on 2026-11-28 in a disposable copy).

## Affected contract clauses

- `REPLAY_STORE=GLOBAL_REQUEST_RESERVATION_THEN_CASE_SCOPED_APPEND_ONLY_LIFECYCLE_RECORD_BEFORE_EVALUATION` (line 35).
- "The case-scoped replay record is local and append-only." (line 120)
- "Replay states are closed … A record never returns to `RESERVED`." (line 98)
- Prohibited direct transitions in the state machine section (line 229); `RequestID / ReplayRecord` is `PERSISTED_AS_EVIDENCE` (line 126).

## Implementation and tests

- `engine.go`: `ReservationStore.Transition`, `ReservationStore.State`; `ReplayRecord` in `types.go` has one `State` and one `reserved_at`, and no per-transition timestamp.
- Tests that read the state: `TestRollbackContainmentAfterRejectedResult` and the `replay_state_test.go` suite. No test checks history or rejects a skipped transition.

## Implications

Lifecycle evidence cannot show the order of states. A defect that skips `CONNECTOR_INVOKED` would leave no trace.

## Alternatives

| Option | Description | Compatibility |
|---|---|---|
| A | Append-only per-request history: each transition appends an immutable entry (`state`, `transitioned_at`); the current state is the last entry; an explicit transition table permits only `RESERVED → {DENIED, CONNECTOR_INVOKED}` and `CONNECTOR_INVOKED → {RESULT_REJECTED, COMPLETED, INDETERMINATE_OUTCOME}`. | Schema change: `ReplayRecord` gains a history or a new `ReplayTransition` object; contract minor version. |
| B | Keep the mutable current state and add a separate append-only transition log used as evidence. | Two sources of truth that must agree; schema addition. |
| C | Amend the contract to "monotonic lifecycle record with terminal states". | Contract change that weakens evidence. |

**Recommendation:** A. The transition table can be introduced first, without a schema change, because it only rejects transitions the contract already forbids.

## Acceptance criteria

1. No stored transition entry is ever modified or removed.
2. Only transitions in the table are accepted; others fail closed with `INTERNAL_INVARIANT_FAILURE`.
3. The current state equals the last history entry.
4. Returned history is a copy; callers cannot mutate the store.

## Required regression tests

- `RESERVED → COMPLETED` rejected (accepted today).
- `RESERVED → RESULT_REJECTED` rejected.
- Full success and rejection paths produce the expected ordered history.
- Mutating a returned history slice does not change the store.
