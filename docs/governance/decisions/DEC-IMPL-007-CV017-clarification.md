# DEC-IMPL-007 — CV-017 Normative Clarification

## 1. Decision metadata

- Parent decision: DEC-IMPL-007
- Proposal: PROP-O2
- Resolution: Alternative B
- Date: 2026-12-22
- Status: Ratified — bounded synthetic scope
- Accountable Human: André Luiz Vieira Bonfim
- Tracking issue: #62
- Draft pull request: #63
- Preparation authorization: comment 7960659777
- Ratification record: comment 7960878339
- Reference candidate: 045f5c07732ed7436874551444f2107841a1e84d

Ratification source:

https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/62#issuecomment-7960878339

Terminology note:

In this document and in the related Issue #62 records,
"Alternative B" denotes the resolution approach selected
for O2-AC-12 in comment 7960659777: a bounded normative
clarification of CV-017.

It does not denote Option B of the PROP-O2 proposal
document, which was not approved.

The approved alternative for PROP-O2 remains A2,
as defined in Issue #62.

## 2. Scope

This clarification applies exclusively to the
bounded synthetic reference slice defined by ADR-0001.

All previously ratified security guarantees remain
applicable. No functional scope expansion is authorized.

## 3. Logical quarantine

Rejected connector material must not be released
as an accepted connector result, policy decision,
or valid evidence.

Rejected connector material must not constitute
an authorization source for subsequent operations.

Logical quarantine does not imply persistent
quarantine, durable retention, or secure deletion.

## 4. Operation completion

A rejected connector execution must not:

- Return ALLOW.
- Release governed material.
- Record successful operation completion.
- Record evidence creation.
- Reactivate a rejected terminal replay state.

These observable guarantees do not establish
the absence of external connector side effects.

## 5. Follow-up authorization

Rejected connector material must not authorize
subsequent operations.

Replay and prohibited state transitions must not
reactivate the rejected request.

Distinct requests must independently satisfy
all applicable authorization, delegation, scope,
context-binding, reservation, and connector
invocation requirements.

## 6. Complementary verification

| Verification | Subject | Evidence assessment |
|---|---|---|
| CV017-B01 | Logical containment | Demonstrated |
| CV017-B02 | No successful completion or evidence creation | Demonstrated |
| CV017-B03 | Terminal state preservation | Demonstrated |
| CV017-B04 | Replay and prohibited transition containment | Demonstrated |
| CV017-B05 | Independent authorization | Supported within tested synthetic scenarios |
| CV017-B06 | Preservation of previous guarantees | Supported by normative review and regression evidence |

Complementary regression sources:

- internal/referenceslice/outcome_resolution_test.go
- internal/referenceslice/outcome_cv017_test.go
- internal/referenceslice/outcome_cv017_completion_test.go
- internal/referenceslice/outcome_cv017_followup_test.go

## 7. Explicit limitations

The following guarantees remain undemonstrated:

- Persistent quarantine.
- Independent external operation counting.
- Absence of external connector side effects.
- Cross-process and restart guarantees.
- Universal authority non-propagation through external components.

These limitations are not waived by this clarification.

## 8. Acceptance and governance boundaries

O2-AC-05: PASS proposed.
O2-AC-12: PASS proposed within the ratified synthetic scope,
subject to final verification.
O2-AC-14: PASS proposed.

The published acceptance matrix must be reconciled
with the complementary evidence before final acceptance.

ALTERNATIVE_B_SELECTED=true
NORMATIVE_CLARIFICATION_RATIFIED=true
DOCUMENTARY_CONSOLIDATION_AUTHORIZED=true
COMPLEMENTARY_TEST_INTEGRATION_AUTHORIZED=true
FULL_ACCEPTANCE_ESTABLISHED=false
FUNCTIONAL_SCOPE_EXPANSION_AUTHORIZED=false
RESIDUAL_RISK_ACCEPTED=false
PRODUCTION_DEPLOYMENT_AUTHORIZED=false
MERGE_AUTHORIZED=false
