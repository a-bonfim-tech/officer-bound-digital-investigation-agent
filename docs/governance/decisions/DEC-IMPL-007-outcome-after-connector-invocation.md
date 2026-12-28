# DEC-IMPL-007 — Outcome After Connector Invocation

## 1. Decision metadata

- Decision ID: DEC-IMPL-007
- Ratification date: 2026-12-22
- Status: Ratified — bounded normative amendment and
  regression-test implementation authorized
- Accountable Human: André Luiz Vieira Bonfim
- Proposal: PROP-O2
- Approved alternative: A2
- Tracking issue: #62
- Authorization record: Issue #62, comment 7958956852
- Reference baseline: f1fd9f6f941e726390c28bf7ae7079c44c5a68e5
- Scope: ADR_0001_BOUNDED_SYNTHETIC_REFERENCE_SLICE

## 2. Context

The literal wording of invariant I-03 does not distinguish
authorization denial from an unsuccessful execution outcome
after connector invocation.

Three findings were reproduced through isolated synthetic
testing:

| Finding | Outcome | Calls | Recorded replay state |
|---|---|---:|---|
| O2-F01 | DENY | 1 | RESULT_REJECTED |
| O2-F02 | DENY | 1 | CONNECTOR_INVOKED |
| O2-F03 | DENY | 0 | RESERVED |

No policy, result or evidence was released in these scenarios.

The experimental source, execution logs and environment
metadata were preserved with SHA-256 integrity verification.

## 3. Ratified decision

Alternative A2 is approved within the bounded synthetic scope.

The authorization decision, external execution outcome and
recorded replay state are distinct semantic concepts.

- PolicyDecision.Decision represents authorization.
- FlowOutcome.Decision represents the external execution outcome.
- ReplayState represents the recorded execution state.

The closed ALLOW/DENY vocabulary remains unchanged.

## 4. Authorized normative amendment

The following clarification of invariant I-03 is authorized:

An authorization denial implies zero connector calls.
Any failure before connector invocation must return DENY
with zero connector calls.

An external DENY after connector invocation represents
an unsuccessful execution and does not imply that the
connector was never called.

Post-invocation failure must not release policy,
connector results or evidence, authorize follow-up
operations, or transition the replay record to DENIED.

If a required replay transition fails, the execution
must fail closed without claiming an unrecorded
terminal state.

No connector invocation is permitted without valid
authorization and satisfaction of the existing
pre-invocation security requirements.

This amendment is restricted to the explicitly authorized
semantic clarification. All other effective contract
requirements remain applicable.

## 5. Acceptance criteria

| ID | Requirement |
|---|---|
| O2-AC-01 | Authorization denial implies zero calls. |
| O2-AC-02 | Post-invocation failures return DENY. |
| O2-AC-03 | Failed executions release no policy, result or evidence. |
| O2-AC-04 | Rejected results record RESULT_REJECTED when the required transition succeeds. |
| O2-AC-05 | Invalid evidence records INDETERMINATE_OUTCOME when the required transition succeeds. |
| O2-AC-06 | Post-invocation storage failure preserves the last successfully recorded state. |
| O2-AC-07 | Persistent pre-invocation storage failure preserves RESERVED in the reproduced scenario. |
| O2-AC-08 | Post-invocation failures never transition to DENIED. |
| O2-AC-09 | Replay-record ownership is preserved. |
| O2-AC-10 | Replay attempts cause no additional invocation. |
| O2-AC-11 | External ALLOW requires recorded completion and valid evidence. |
| O2-AC-12 | CV-017 semantics are preserved. |
| O2-AC-13 | Schemas and interfaces remain unchanged. |
| O2-AC-14 | Existing ratified guarantees are preserved. |
| O2-AC-15 | Regression suite, race detector and Go vet pass. |
| O2-AC-16 | Storage and recovery limitations are documented. |

Acceptance criteria remain subject to verification.
Undemonstrated criteria must not be reported as satisfied.

## 6. Governance dependencies

- DEC-CONTRACT-001
- DEC-SPEC-001
- DEC-IMPL-003
- DEC-IMPL-004
- DEC-IMPL-005 R2
- DEC-IMPL-006

All applicable guarantees established by these decisions
remain effective except for the explicitly authorized
clarification of I-03.

## 7. Implementation boundaries

Authorized:

- Retention of this decision.
- Narrowly scoped normative clarification.
- Supporting governance documentation.
- Regression-test implementation and execution.
- Acceptance and evidence documentation.

Excluded:

- Functional engine modifications.
- JSON schema modifications.
- New outcome fields or decision values.
- Replay-state transition relation modifications.
- Changes to CV-017 semantics.
- Durable storage implementation.
- Automatic recovery or retry mechanisms.
- PROP-O3.2 and PROP-O4.
- Production deployment.

## 8. Limitations

The existing in-memory storage implementation does not
demonstrate durable replay protection across process
restarts or independent processes.

A failed replay transition may leave the last successfully
recorded non-terminal state unchanged.

No automatic recovery or retry guarantee is established.

## 9. Authorization record

    DECISION_ID=DEC-IMPL-007
    PROPOSAL=PROP-O2
    APPROVED_ALTERNATIVE=A2
    RATIFICATION_DATE=2026-12-22
    AUTHORIZATION_ISSUE=62
    AUTHORIZATION_COMMENT=7958956852
    BOUNDED_NORMATIVE_AMENDMENT_AUTHORIZED=true
    REGRESSION_TEST_IMPLEMENTATION_AUTHORIZED=true
    FUNCTIONAL_ENGINE_MODIFICATION_AUTHORIZED=false
    SCHEMA_MODIFICATION_AUTHORIZED=false
    PRODUCTION_DEPLOYMENT_AUTHORIZED=false
    RESIDUAL_RISK_ACCEPTED=false
    MERGE_AUTHORIZED=false

## 10. Implementation disposition

Pending implementation, verification and separately
authorized integration.

Ratification alone does not establish satisfaction of
the acceptance criteria or completion of PROP-O2.


## 11. Post-merge integration record

This section records subsequent integration evidence.
It does not amend the original ratified decision.

- Approved alternative: A2
- Tracking issue: #62
- Integrated pull request: #63
- Integration timestamp: 2026-12-28T16:24:30Z
- Authorized candidate: `2001c29e9ea25e8617b507dba345d86a80d5503e`
- Merge commit: `17e556ff248c86903d5485c47c2e7860f18ade00`
- Validated Git tree: `34f2872d07e3247d0c9e0d96695dace7195f0c83`

### 11.1. Accountable Human merge authorization

https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/62#issuecomment-8156755657

The authorization waived the independent human review
requested in PR #63. That review was not performed.
An AI-assisted technical review was performed; it is not
an independent human review.

### 11.2. Verification results

- Official pre-merge CI: SUCCESS (52334785049).
- Official post-merge CI: SUCCESS (52336262714).
- Integrated Git tree equivalence: PASS.
- Acceptance criteria: 16/16 PASS within the ratified
  bounded synthetic scope.

### 11.3. Governance boundaries

All limitations stated in this decision and in the CV-017
clarification remain applicable.

Integration does not constitute production authorization,
independent security certification or definitive residual
risk acceptance.
