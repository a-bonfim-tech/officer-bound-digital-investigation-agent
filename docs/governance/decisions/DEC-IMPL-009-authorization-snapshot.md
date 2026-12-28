# DEC-IMPL-009 — Authorization Snapshot Before Evaluation

| Field | Value |
|---|---|
| Decision ID | DEC-IMPL-009 |
| Status | Ratified — bounded synthetic implementation authorized |
| Ratification date | 2026-12-28 |
| Accountable Human | André Luiz Vieira Bonfim |
| Proposal | [PROP-F2](proposals/PROP-F2-authorization-snapshot.md), Option A |
| Tracking issue | [#66](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/66) |
| Authorization record | [Issue #66, comment 8163814504](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/66#issuecomment-8163814504) |
| Pre-change reference | `17e556ff248c86903d5485c47c2e7860f18ade00` |
| Scope | ADR_0001_BOUNDED_SYNTHETIC_REFERENCE_SLICE |
| Drafting | AI-assisted; ratified by the Accountable Human |

## 1. Context

The engine evaluates the grant and delegation before the connector call and reads them again afterwards to build the evidence. In a synthetic reproduction, a change in between produced `ALLOW` with evidence citing a grant that was never evaluated. The governing invariant was not violated. See PROP-F2.

## 2. Ratified decision

1. `Execute` copies the grant, the delegation and the connector capability, including their lists, before validation. Only the copies are evaluated and recorded.
2. `Execute` copies `result_data` before validating the connector result.
3. `Engine` receives an unexported fault injection field, `evidenceFault`, used only by tests and `nil` in normal use. It replaces the fault mechanism of the O2-AC-05 test, which depended on the corrected defect.

## 3. Boundaries

Authorized changes: `engine.go`, the O2-AC-05 test, new F2 regression tests, and supporting documentation and evidence.

Excluded: interfaces, JSON schemas, contract text, replay transitions, new dependencies, DEC-IMPL-008, PROP-F1, PROP-T1 and production use.

The existing entry for the O2-AC-05 test in the PROP-O2 evidence index is historical and must not be replaced. New evidence is recorded separately.

## 4. Acceptance criteria

The seven criteria of PROP-F2 apply.

## 5. Residual limitation

A concurrent write while the copy is being made is not prevented. Callers must not modify the input when `Execute` starts. This must be documented.

## 6. Order

This correction precedes DEC-IMPL-008 and PROP-F1, whose prototypes change adjacent lines.

## 7. Rollback

Revert the corrective merge and record the reopened finding.

## 8. Authority

The Accountable Human ratified this decision in the tracking issue on 2026-12-28 (comment 8163814504). It authorizes bounded synthetic implementation only. Merge, production deployment and residual risk acceptance remain separate decisions.

## 9. Post-merge integration record

This section does not amend the ratified decision.

- Integrated pull request: #67, 2026-12-28T20:54:09Z
- Authorized candidate: `b18f365764e4550165ac429fb47b8c6801f69819`
- Merge commit: `3860b32268b00937fe399fe44cf9cc955f10f219`
- Validated Git tree: `4d0bc0a4856a970362d5db46daf3cb7d1ea15ab4`
- Merge authorization: https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/pull/67#issuecomment-8163969937
- Independent human review: not performed; waived in the merge authorization.
- Official CI: pre-merge SUCCESS (52382896479); post-merge SUCCESS (52383536219).
