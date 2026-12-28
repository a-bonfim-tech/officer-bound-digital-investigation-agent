# PROP-F1 — Outcome of a Connector-Reported Failure

| Field | Value |
|---|---|
| Status | `Proposed — not effective` |
| Date | 2026-12-28 |
| Finding | F1 (new; identifier provisional) |
| Reviewed baseline | `5f3782acc10933505f04540d1c2a7e7a76c00617` (first observed on `f1fd9f6f941e726390c28bf7ae7079c44c5a68e5`) |
| Decision owner | André Luiz Vieira Bonfim (Accountable Human) |
| Drafting | AI-assisted draft; requires human review |

## Finding

`ConnectorResult.status` may be `SUCCESS` or `FAILURE`. The engine validates the value but never acts on it. A well-formed `FAILURE` result is processed as success:

| Observed on the baseline | Value |
|---|---|
| Decision | `ALLOW` |
| Evidence envelope | Created |
| Replay state | `COMPLETED` |
| Audit events | `AUTHORIZATION_ALLOWED`, `CONNECTOR_INVOKED`, `OPERATION_COMPLETED`, `EVIDENCE_CREATED` |
| Connector calls | 1 |

The outcome is the same with empty `result_data`. The envelope has no status field. Since DEC-IMPL-008, `result_digest` covers the status, but only a verifier who also holds the connector result can see the failure.

## Affected requirements and contract clauses

- `I-02`: evidence requires completed authorized operation.
- `EVID-REQ-131`: acquisition failure shall not fabricate a complete evidence object.
- `EVID-REQ-123`: an acquisition event shall not conceal failed or partial collection.
- `EVID-REQ-791`: connector errors and partial results shall be recorded.
- `CONN-REQ-559`: connector failures shall not corrupt evidence.
- Contract, "State Machine and Invariants": lists the terminal state `CONNECTOR_FAILED`. The implementation never reaches it, and the replay vocabulary has no equivalent.

The contract does not say what a `FAILURE` status must cause. No existing test and no golden vector covers it.

## Implications

In an investigation, "the source was not collected" could be presented as "the source was collected". External exploitability is not established: the only connector is a local mock.

## Alternatives

| Option | Description | Compatibility |
|---|---|---|
| A | Treat `FAILURE` as a rejected result, using existing vocabulary: `DENY`, `MALFORMED_CONNECTOR_RESULT`, state `RESULT_REJECTED`, no evidence. | No schema change. The code is imprecise: the result is well-formed. |
| B | Add precise vocabulary: an error code, an audit event type and a replay state for a failed operation. | Changes three closed vocabularies, their counts and the schema version. |
| C | Keep `ALLOW` and create evidence marked as failed. | Needs a new envelope field and a change to I-02. Callers that check only `ALLOW` would still be misled. |
| D | A now, B later together with the schema change already planned for the PROP-T1 checkpoint. | Closes the defect first and groups the vocabulary changes in one schema revision. |

**Recommendation:** D.

## Phase 1: existing vocabulary

After structural, binding and authority-content checks, any status other than `SUCCESS` returns:

| Element | Value |
|---|---|
| Decision | `DENY` |
| Error code | `MALFORMED_CONNECTOR_RESULT` |
| Diagnostic detail | `connector reported failure` |
| Replay state | `RESULT_REJECTED` |
| Audit event | `CONNECTOR_RESULT_REJECTED` |
| Evidence and result | None |

**Known limitation:** the audit event does not carry the diagnostic detail. Until phase 2, the audit trail cannot distinguish a reported failure from a malformed or malicious result. The contract must state this.

## Phase 2: precise vocabulary (separate decision)

Proposed names, to be confirmed: error code `CONNECTOR_OPERATION_FAILED`, audit event `OPERATION_FAILED`, replay state `CONNECTOR_FAILED` (name already used by the contract state machine).

A reported failure does not prove that nothing happened at the source. Phase 2 must therefore decide when a failure is `CONNECTOR_FAILED` and when it is `INDETERMINATE_OUTCOME`.

## Prototype evidence

Local and exploratory, in a disposable copy of the reviewed baseline. Go **1.27.5** on Linux, not the required 1.26.5: an indication, not acceptance evidence.

| Check | Result |
|---|---|
| `FAILURE`, with and without `result_data` | `DENY`, no evidence, `RESULT_REJECTED`, one call |
| Retry with the same `request_id` | `REPLAY_DETECTED`, no further call |
| Existing suite, `go vet`, `gofmt` | PASS |

The existing suite passes both before and after the change, which confirms that it does not cover this case.

## Acceptance criteria (phase 1)

1. `FAILURE` never yields `ALLOW`, a result, evidence, `OPERATION_COMPLETED` or `EVIDENCE_CREATED`.
2. The replay state is `RESULT_REJECTED` and the connector was called exactly once.
3. A retry with the same `request_id` causes no further call.
4. If the state transition fails, the outcome is still `DENY` without evidence.
5. `SUCCESS` behaviour is unchanged.
6. The contract states the rule and its known limitation.
7. The existing suite, race detector and official CI pass on Go 1.26.5.

## Required regression tests

- `FAILURE` with data, with empty data and with authority-like content.
- Injected transition failure after a `FAILURE` result.
- Retry after `FAILURE`.
- A contract vector for a well-formed `FAILURE` result.

## Relationship to other decisions

- **DEC-IMPL-008:** integrated through PR #68. It makes `result_digest` cover the status but does not change the outcome.
- **PROP-O2 / DEC-IMPL-007:** integrated through PR #63. Its semantics of an external `DENY` after connector invocation apply here unchanged. It does not cover a well-formed `FAILURE` result.
- **PROP-T1:** phase 1 should be integrated before the log, so that false completion entries are not preserved in an append-only record.

## Decision required

Ratify Option D and authorize phase 1 only?

## Subsequent governance disposition

Option D, phase 1 only, was ratified on 2026-12-28 through [DEC-IMPL-010](../DEC-IMPL-010-connector-reported-failure.md) and [Issue #69](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/69). Phase 2 remains undecided. The content above is retained as the historical proposal.
