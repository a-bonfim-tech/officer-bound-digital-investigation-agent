# PROP-O2 — Technical Acceptance Matrix

## 1. Verification metadata

- Date: 2026-12-22
- Proposal: PROP-O2
- Approved alternative: A2
- Governance decision: DEC-IMPL-007
- Tracking issue: #62
- Authorization comment: 7958956852
- Accountable Human: André Luiz Vieira Bonfim
- Scope: ADR_0001_BOUNDED_SYNTHETIC_REFERENCE_SLICE
- Reference baseline: f1fd9f6f941e726390c28bf7ae7079c44c5a68e5
- Verified candidate: 0e80aad890023d66025113040a045badc4d14b38
- Verified tree: 7d2b72a8854fd06c4cfb7df597361380d53cc9c1
- Status: Technical verification with outstanding limitations

## 2. Implementation disposition

Alternative A2 distinguishes authorization decisions,
external execution outcomes and recorded replay states.

The normative clarification of I-03 was implemented
under DEC-IMPL-007.

No functional engine, interface, JSON schema or
replay-state transition relation was modified.

## 3. Acceptance matrix

PASS denotes demonstrated satisfaction within the
bounded synthetic verification scope.

PARTIAL denotes supporting evidence without complete
demonstration of the acceptance criterion.

PENDING denotes an outstanding verification activity.

| Criterion | Verification evidence | Status |
|---|---|---|
| O2-AC-01 | Authorization denial and zero connector calls | PASS |
| O2-AC-02 | External DENY after tested post-invocation failures | PASS |
| O2-AC-03 | No policy, result or evidence released in tested failures | PASS |
| O2-AC-04 | Rejected result records RESULT_REJECTED | PASS |
| O2-AC-05 | Invalid evidence validation and permitted indeterminate transition | PARTIAL |
| O2-AC-06 | Last recorded state preserved after storage failure | PASS |
| O2-AC-07 | Persistent pre-invocation failure preserves RESERVED | PASS |
| O2-AC-08 | Post-invocation failures do not record DENIED | PASS |
| O2-AC-09 | Replay-record ownership preserved | PASS |
| O2-AC-10 | Replay attempts produce zero additional invocations | PASS |
| O2-AC-11 | Successful execution requires completion and valid evidence | PASS |
| O2-AC-12 | Rejected-result containment and replay protection | PARTIAL |
| O2-AC-13 | Existing schemas and interfaces unchanged | PASS |
| O2-AC-14 | Prior ratified guarantees and regression preservation | PENDING |
| O2-AC-15 | Full regression suite, race detector and Go vet | PASS |
| O2-AC-16 | Storage and recovery limitations documented | PASS |

## 4. Regression verification

- O2 regression scenarios: 16/16 PASS.
- Replay transition matrix: 48/48 PASS.
- Full regression suite: PASS.
- Full race detector: PASS.
- Go vet: PASS.
- Gofmt: PASS.
- O1 regression preservation: PASS.
- Replay regression preservation: PASS.
- Functional integrity: PASS.
- Git diff check: PASS.

Passing regression scenarios do not automatically
establish satisfaction of every acceptance criterion.

## 5. Outstanding verification limitations

### O2-AC-05

Component-level validation demonstrates rejection of
invalid evidence objects.

The replay transition matrix demonstrates that
CONNECTOR_INVOKED to INDETERMINATE_OUTCOME is permitted.

The complete post-invocation invalid-evidence execution
path has not been experimentally reproduced.

This criterion remains PARTIAL.

### O2-AC-12

The bounded synthetic tests demonstrate containment
after malformed connector results and rejection of
subsequent replay attempts.

They do not establish containment of every possible
follow-up operation or complete CV-017 coverage.

This criterion remains PARTIAL.

### O2-AC-14

The existing functional implementation is unchanged
and the regression suite passes.

Final documentary reconciliation against the applicable
ratified governance decisions remains pending.

## 6. Evidence preservation

The original experimental evidence and the subsequent
regression evidence were retained separately.

The regression evidence includes:

- Nine verification logs.
- Regression test source.
- Normative amendment diff.
- Environment metadata.
- Verification exit codes.
- SHA-256 integrity manifest.

Thirteen evidence artifacts passed SHA-256 verification.

Local evidence directory:

    o2-regression.BBXtTD

The committed regression source was compared against
the preserved evidence copy.

## 7. Storage and recovery boundaries

The bounded synthetic implementation does not
demonstrate:

- Durable replay protection.
- Cross-process replay protection.
- Automatic recovery after storage failure.
- Automatic retry guarantees.
- Production readiness.

A failed replay transition may preserve a non-terminal
recorded state.

## 8. Technical disposition

    ACCEPTANCE_CRITERIA_TOTAL=16
    ACCEPTANCE_CRITERIA_PASS=13
    ACCEPTANCE_CRITERIA_PARTIAL=2
    ACCEPTANCE_CRITERIA_PENDING=1
    FULL_REGRESSION_PASS=true
    FUNCTIONAL_ENGINE_MODIFIED=false
    SCHEMAS_MODIFIED=false
    FULL_ACCEPTANCE_ESTABLISHED=false
    RESIDUAL_RISK_ACCEPTED=false
    PRODUCTION_DEPLOYMENT_AUTHORIZED=false
    MERGE_AUTHORIZED=false

The implementation remains subject to final documentary
review and explicit human governance disposition.

No outstanding criterion is represented as satisfied.

This report does not authorize integration, production
deployment or acceptance of residual risk.


## Accountable Human Disposition

- Authorization record: Issue #62, comment 7959717835
- Author: a-bonfim-tech
- Created at: 2026-12-22T16:56:05Z
- Updated at: 2026-12-22T16:56:05Z
- Authorization URL: https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/62#issuecomment-7959717835
- Verified candidate: 0e80aad890023d66025113040a045badc4d14b38
- Authorization body SHA-256: `3e5400d06e87b43dd969de7e0b03ca4d6bbdfe1004ba484cd7760f6f50bb7501`

The Accountable Human authorizes consolidation and
commit of the technical verification documentation,
publication of the candidate branch, and preparation
of a Draft Pull Request for further review.

The outstanding acceptance criteria remain merge
blockers:

- O2-AC-05: PARTIAL.
- O2-AC-12: PARTIAL.
- O2-AC-14: PENDING.

    DOCUMENTATION_CONSOLIDATION_AUTHORIZED=true
    DOCUMENTATION_COMMIT_AUTHORIZED=true
    CANDIDATE_BRANCH_PUBLICATION_AUTHORIZED=true
    DRAFT_PULL_REQUEST_AUTHORIZED=true
    FULL_ACCEPTANCE_ESTABLISHED=false
    RESIDUAL_RISK_ACCEPTED=false
    PRODUCTION_DEPLOYMENT_AUTHORIZED=false
    MERGE_AUTHORIZED=false

The authorization does not resolve the outstanding
acceptance criteria or extend the bounded synthetic
implementation scope.


---

## Complementary acceptance assessment

Date: 2026-12-22

Reference candidate: 045f5c07732ed7436874551444f2107841a1e84d

Ratification:
https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/62#issuecomment-7960878339

Normative addendum:
`docs/governance/decisions/DEC-IMPL-007-CV017-clarification.md`

This assessment supplements the historical matrix above.
It does not rewrite the earlier human disposition.

| Criterion | Historical status | Complementary assessment |
|---|---|---|
| O2-AC-05 | PARTIAL | PASS proposed |
| O2-AC-12 | PARTIAL | PASS proposed within ratified synthetic scope |
| O2-AC-14 | PENDING | PASS proposed |

### O2-AC-05

Instrumented post-invocation verification demonstrates
invalid evidence rejection and the permitted transition
to INDETERMINATE_OUTCOME.

### O2-AC-12

Complementary verification supports logical containment,
absence of successful completion and evidence creation,
terminal state preservation, replay containment and
independent authorization of distinct requests.

The assessment is restricted to the ratified bounded
synthetic interpretation of CV-017.

### O2-AC-14

Normative reconciliation and fifty top-level regression
tests support preservation of previously ratified
security guarantees.

### Remaining limitations

- Persistent quarantine is not demonstrated.
- Independent external operation counting is not demonstrated.
- Absence of external connector side effects is not demonstrated.
- Cross-process and restart guarantees are not demonstrated.
- Universal authority non-propagation is not demonstrated.
- Production readiness is not established.

### Proposed acceptance accounting

    ACCEPTANCE_CRITERIA_TOTAL=16
    ACCEPTANCE_CRITERIA_PASS_PROPOSED=16
    ACCEPTANCE_CRITERIA_PARTIAL_PROPOSED=0
    ACCEPTANCE_CRITERIA_PENDING_PROPOSED=0
    FINAL_CANDIDATE_VERIFICATION_PENDING=true
    NORMATIVE_CLARIFICATION_RATIFIED=true
    FULL_ACCEPTANCE_ESTABLISHED=false
    FUNCTIONAL_SCOPE_EXPANSION_AUTHORIZED=false
    RESIDUAL_RISK_ACCEPTED=false
    PRODUCTION_DEPLOYMENT_AUTHORIZED=false
    MERGE_AUTHORIZED=false

The proposed classification requires final verification
of the consolidated candidate and subsequent human review.


---

## Final accountable human acceptance

Date: 2026-12-22

Accepted candidate: 12d6d48514f638164ebae652038a2ce37becfbca

Accepted Git tree: 3548e4222677056ee9e075bdc4e88fd372b9560d

Official CI run: 51125365335.

Formal acceptance record:

https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/62#issuecomment-7961311458

The Accountable Human formally accepted PROP-O2
within the ratified bounded synthetic reference slice.

| Criterion | Final disposition |
|---|---|
| O2-AC-05 | PASS |
| O2-AC-12 | PASS within ratified bounded synthetic scope |
| O2-AC-14 | PASS |

All other previously approved criteria remain unchanged.

### Final acceptance accounting

    ACCEPTANCE_CRITERIA_TOTAL=16
    ACCEPTANCE_CRITERIA_PASS=16
    ACCEPTANCE_CRITERIA_PARTIAL=0
    ACCEPTANCE_CRITERIA_PENDING=0
    BOUNDED_SYNTHETIC_ACCEPTANCE_ESTABLISHED=true
    FULL_ACCEPTANCE_ESTABLISHED=true
    FUNCTIONAL_SCOPE_EXPANSION_AUTHORIZED=false
    RESIDUAL_RISK_ACCEPTED=false
    PRODUCTION_DEPLOYMENT_AUTHORIZED=false
    MERGE_AUTHORIZED=false

Full acceptance applies exclusively to the
identified candidate and ratified synthetic scope.

### Preserved limitations

- Persistent quarantine is not demonstrated.
- Independent external operation counting is not demonstrated.
- Absence of external connector side effects is not demonstrated.
- Cross-process and restart guarantees are not demonstrated.
- Universal authority non-propagation is not demonstrated.
- Production readiness is not established.

### Integration boundary

This documentary reconciliation does not extend
acceptance automatically to a subsequent Git revision.

The final integration candidate requires verification
and separate explicit merge authorization.

Historical assessments above remain preserved.


## Post-merge acceptance disposition

- Governance decision: DEC-IMPL-007.
- Approved alternative: A2.
- Integrated pull request: #63.
- Official pre-merge CI: SUCCESS (52334785049).
- Official post-merge CI: SUCCESS (52336262714).
- Integrated Git tree equivalence: PASS.

The final classification of 16/16 PASS is unchanged and
applies only to the bounded synthetic reference slice.
