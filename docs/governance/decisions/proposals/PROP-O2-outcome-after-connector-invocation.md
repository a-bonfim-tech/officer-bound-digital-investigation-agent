# PROP-O2 — Outcome Value After Connector Invocation

| Field | Value |
|---|---|
| Status | `Proposed — not effective` |
| Date | 2026-11-28 |
| Finding | O2 (`DEC-IMPL-003`) |
| Decision owner | André Luiz Vieira Bonfim (Accountable Human) |

## Finding

When the connector has already been called and its result is then rejected (or a post-call state transition fails), `Execute` returns `Decision = DENY` with one connector call.

## Affected contract clauses

- `I-03 DENY implies zero connector calls` (line 234).
- "Every pre-ALLOW failure maps to `DENY`, zero connector calls, zero operations, no evidence envelope … Invalid connector output makes the prior `ALLOW` non-reusable, permits no follow-up operation and creates no valid evidence." (line 197)
- "Only `ALLOW` and `DENY` are decision values." (line 112)
- Vector `CV-017-malicious-connector-result`: `expected_policy_consequence=NO_FOLLOW_UP_NO_VALID_EVIDENCE`, `expected_connector_calls=1`.

Read literally, I-03 conflicts with the implementation. Line 197 restricts the zero-call rule to pre-ALLOW failures, and CV-017 names a consequence that is neither `ALLOW` nor `DENY`.

## Implementation and tests

- `engine.go`: `afterInvocation` and the `COMPLETED` failure path return `FlowOutcome{Decision: PolicyDeny}`.
- Tests: `TestMalformedConnectorResultRejected`, `TestRollbackContainmentAfterRejectedResult`, `TestRejectedResultIsNeverRecordedAsDenied`, `TestCompletedTransitionFailureNeverReturnsAllow`.

## Implications

The external `DENY` is fail-closed and safe for a caller that checks only `Decision`. It does, however, mix two facts: the policy decision was `ALLOW`, and the operation produced no valid evidence. An auditor applying I-03 literally would read the outcome as a violation.

## Alternatives

| Option | Description | Compatibility |
|---|---|---|
| A | Clarify the contract: I-03 becomes "A pre-ALLOW `DENY` implies zero connector calls"; add "After invocation, a rejected result or unrecorded completion is reported externally as `DENY` with no result and no evidence; the replay record is `RESULT_REJECTED` or `INDETERMINATE_OUTCOME`." | Contract clarification only; no code change; matches line 197 and CV-017. |
| B | Add a separate closed `Outcome` field (`COMPLETED`, `RESULT_REJECTED`, `INDETERMINATE`) and return the original `ALLOW` decision in `Decision`. | Interface change. A caller that checks only `Decision == ALLOW` would treat a rejected result as success; unsafe default. |
| C | Keep `Decision = DENY` and add `Outcome` as in B. | Additive interface change; keeps the fail-closed external value. |

**Recommendation:** A now, optionally C later. A removes the literal conflict without weakening fail-closed behaviour. B is not recommended.

## Acceptance criteria

1. Contract text and implementation agree on the external value after invocation.
2. Every post-call failure: no result, no evidence, connector calls = 1, record `RESULT_REJECTED` or `INDETERMINATE_OUTCOME`.
3. Every pre-ALLOW failure: `DENY`, connector calls = 0, record `DENIED` or none.

## Required regression tests

- Existing post-call tests keep passing.
- A table test asserting criteria 2 and 3 for each failure path, including the connector-call count.


## Subsequent governance disposition

On 2026-12-22, the Accountable Human ratified Alternative A2
through DEC-IMPL-007 and Issue #62. A2 is defined in
Issue #62; it is not one of the options listed above.

- [DEC-IMPL-007](../DEC-IMPL-007-outcome-after-connector-invocation.md)
- [CV-017 clarification](../DEC-IMPL-007-CV017-clarification.md)
- [Tracking issue #62](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/62)

The original alternatives, recommendation and acceptance
criteria above are retained as historical proposal content.

Alternative A2 was integrated into main through PR #63
on 2026-12-28 at 16:24:30 UTC.

Production authorization and definitive residual risk
acceptance have not been granted.
