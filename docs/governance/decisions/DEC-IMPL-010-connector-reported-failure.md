# DEC-IMPL-010 — Connector-Reported Failure, Phase 1

| Field | Value |
|---|---|
| Decision ID | DEC-IMPL-010 |
| Status | Ratified — bounded synthetic implementation of phase 1 authorized |
| Ratification date | 2026-12-28 |
| Accountable Human | André Luiz Vieira Bonfim |
| Proposal | [PROP-F1](proposals/PROP-F1-connector-reported-failure.md), Option D, phase 1 only |
| Tracking issue | [#69](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/69) |
| Authorization record | [Issue #69, comment 8164208106](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/69#issuecomment-8164208106) |
| Pre-change reference | `5f3782acc10933505f04540d1c2a7e7a76c00617` |
| Scope | ADR_0001_BOUNDED_SYNTHETIC_REFERENCE_SLICE |
| Drafting | AI-assisted; ratified by the Accountable Human |

## 1. Context

A well-formed connector result with status `FAILURE` currently produces `ALLOW`, evidence and `OPERATION_COMPLETED`. See PROP-F1.

## 2. Ratified decision

After the structural, binding and authority-content checks, any status other than `SUCCESS` returns `DENY` with `MALFORMED_CONNECTOR_RESULT`, records `RESULT_REJECTED`, emits `CONNECTOR_RESULT_REJECTED` and releases no result or evidence.

## 3. Authorized changes

- `engine.go` and regression tests.
- Contract text: the rule and its known limitation, with an amendment entry. Version and `schema_version` stay `2.0.0`.
- One contract vector for a well-formed `FAILURE` result.
- Supporting documentation and evidence.

Excluded: JSON schemas, closed vocabularies, interfaces, new fault injection fields, new dependencies, phase 2, PROP-T1 and production use.

## 4. Known limitation

The audit trail cannot distinguish a reported failure from a malformed or malicious result until phase 2.

## 5. Acceptance criteria

The seven phase 1 criteria of PROP-F1 apply.

## 6. Rollback

Revert the corrective merge and record the reopened finding.

## 7. Authority

The Accountable Human ratified this decision in the tracking issue on 2026-12-28 (comment 8164208106). It authorizes the bounded synthetic implementation of phase 1 only. Phase 2, merge, production deployment and residual risk acceptance remain separate decisions.

## 8. Post-merge integration record

This section does not amend the ratified decision.

- Integrated pull request: #70, 2026-12-28T21:06:37Z
- Authorized candidate: `480ac2a7189b7850ac5e11aeb3a3b85cb0997f32`
- Merge commit: `c03bc8fabd6b7effce307ecf56bf32ceb88a855e`
- Validated Git tree: `5e68dae7c3ba22156b6b69bba6e6ff46d189d35c`
- Merge authorization: https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/pull/70#issuecomment-8164288639
- Independent human review: not performed; waived in the merge authorization.
- Official CI: pre-merge SUCCESS (52385204388); post-merge SUCCESS (52385644451).
