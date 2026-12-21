# DEC-IMPL-006 — Distinct Audit Event Identifiers

## 1. Decision metadata

- Decision ID: DEC-IMPL-006
- Date: 2026-12-21
- Status: Ratified — bounded synthetic implementation authorized
- Accountable Human: André Luiz Vieira Bonfim
- Proposal: PROP-O1
- Approved alternative: B2
- Tracking issue: #59
- Authorization record: Issue #59, comment 7923715033
- Reference commit: 5d0de342d48914ac575287a97062dc6d120ec5d3
- Scope: ADR_0001_BOUNDED_SYNTHETIC_REFERENCE_SLICE

## 2. Context

Local synthetic testing reproduced three inconsistencies:

- O1-F01: Four successful audit events share one identifier.
- O1-F02: Six audit events across three execution attempts share one identifier.
- O1-F03: An invalid caller-supplied identifier is propagated into a rejection audit event.

Static analysis additionally identified early rejection paths requiring audit identifier generation independently of successful input validation (O1-F04).

Experimental source files, execution logs and environment metadata have been preserved locally with SHA-256 integrity verification.

## 3. Ratified decision

Alternative B2 is approved exclusively within the bounded synthetic reference slice.

Audit event identifiers shall be generated under the authority of the audit producer rather than reused directly from caller-supplied identifiers.

The implementation shall preserve the existing contractual identifier format and provide explicit collision handling, concurrency safety and controlled test reproducibility.

Necessary identifiers shall be reserved before connector invocation.

Existing caller identifier validation shall remain effective.

## 4. Security requirements

The implementation shall preserve:

- DEC-IMPL-003 replay ownership and pre-invocation binding guarantees.
- DEC-IMPL-004 single-instant time evaluation.
- DEC-IMPL-005 R2 closed replay state transition relation and validation precedence.
- Existing authorization boundaries.
- Fail-closed behavior.
- Case and request isolation.
- Existing security contracts and JSON schemas.
- Existing audit event vocabulary.

Identifier generation or reservation failure shall not permit connector invocation.

No invalid, duplicate or fabricated audit event identifier shall be emitted as a fallback.

## 5. Acceptance criteria

All 20 acceptance criteria documented in Issue #59 apply.

Implementation acceptance requires documented regression testing, collision and failure testing, concurrency validation, schema compliance, race detection and successful execution of the existing test suite.

Acceptance criteria shall be traced to reproducible validation evidence.

## 6. Implementation boundaries

The following remain outside the authorized scope:

- PROP-O2.
- PROP-O3.2.
- PROP-O4.
- Production deployment.
- Real operational data.
- Contract or schema modifications.
- New external runtime dependencies.

## 7. Residual limitations

An in-memory identifier registry cannot establish absolute uniqueness across independent processes and restarts.

Cryptographically secure identifier generation reduces collision probability but does not independently establish persistent global uniqueness.

Full contractual compliance across persistent evidence lifecycles remains unverified.

These limitations are acknowledged for the bounded synthetic experiment and do not constitute definitive residual risk acceptance.

## 8. Verification and integration gates

The implementation shall follow a documented RED-GREEN-REFACTOR sequence.

Validation evidence shall include:

- Reference commit identification.
- Regression test results.
- Full test suite results.
- Race detector results.
- Go vet and formatting checks.
- Official CI results.
- Evidence integrity references.

Integration into the main branch requires separate Accountable Human authorization.

Post-merge validation and final evidence registration are mandatory before implementation-cycle closure.

## 9. Authority

This decision records the Accountable Human authorization published on 2026-12-21 in Issue #59.

It authorizes bounded synthetic implementation only.

It does not authorize production deployment, definitive residual risk acceptance or advance pull request integration.
