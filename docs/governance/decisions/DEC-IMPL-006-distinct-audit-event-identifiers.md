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

## 10. Complementary authorized dispositions

### 10.1 O1-F04 — original static finding

The original O1-F04 identifies the need for independent audit
identifier generation in early rejection paths.

This historical finding retains its original designation.

### 10.2 O1-F04-S1 — Invalid Governed Rejection Audit

The complementary contractual finding discovered during GREEN-6A
was authorized under the designation O1-F04 in Issue #59.

O1-F04-S1 is used here solely to distinguish that complementary
finding from the original static observation.

Authorization record:

https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/59#issuecomment-7925088675

Alternative A was approved.

Rejection AuditEvent objects are validated before emission.
Contractually invalid objects are not emitted when valid and
attributable contextual information is unavailable.

No contextual identifiers are fabricated.

The DENY decision and applicable original error are preserved.
The absence of structured audit events in non-attributable
scenarios is an explicitly recognized audit limitation.

### 10.3 O1-OBS-01 — Audit Failure Precedence

Authorization record:

https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/59#issuecomment-7925400137

Alternative A was approved.

Initial audit identifier generation or reservation failure
returns INTERNAL_INVARIANT_FAILURE and prevents connector
invocation.

Under simultaneous failures, this error may mask other
rejection codes that would otherwise be returned.

This diagnostic limitation does not authorize weakening
fail-closed behavior, replay ownership, temporal evaluation,
or existing authorization boundaries.

### 10.4 O1-OBS-02 — Independent Caller Identifier Coincidence

Deterministic synthetic testing demonstrated that a valid
caller-supplied identifier may coincide with an independently
generated and reserved producer identifier.

Equality alone does not demonstrate direct reuse of caller
input. Producer-controlled generation and successful
reservation remain mandatory.

This is an implementation observation, not a new normative
decision or authorization.

## 11. Implementation limitations

| ID | Limitation |
|---|---|
| LIM-O1-01 | Absolute uniqueness across independent processes is not established. |
| LIM-O1-02 | In-memory reservations do not survive process restarts. |
| LIM-O1-03 | The registry grows as identifiers are reserved. |
| LIM-O1-04 | Reserved but unused identifiers remain unavailable for reuse. |
| LIM-O1-05 | Non-attributable rejection contexts may produce no structured audit event. |
| LIM-O1-06 | Initial audit failures may mask other simultaneous rejection codes. |
| LIM-O1-07 | Independently generated identifiers may coincide with valid caller identifiers. |
| LIM-O1-08 | Returned objects are not guaranteed to be tamper-proof after delivery. |

The default producer uses a shared in-memory registry within
one process. The registry does not establish distributed or
persistent global uniqueness.

A successful execution reserves five identifiers and emits
four audit events. The unused rejection identifier remains
reserved.

Partially completed reservations are not released for reuse
when subsequent generation or reservation fails.

These limitations are documented within the authorized
synthetic scope. Definitive residual risk acceptance and
production authorization have not been granted.

## 12. Local implementation verification status

The RED-GREEN-REFACTOR cycle has produced the following
local verification results:

- 28 permanent PROP-O1 tests passed.
- Full regression suite passed.
- Race detector passed.
- Go vet passed.
- Formatting and diff checks passed.
- 85 historical evidence files were verified locally
  across the investigation and implementation stages.

The evidence count includes historical RED-phase evidence
and does not imply that every historical test passed.

The REFACTOR review did not identify a justified functional
change to the validated implementation.

Final acceptance traceability, clean-environment validation,
official CI, separate merge authorization and post-merge
verification remain integration gates.

No production deployment or definitive residual risk
acceptance is authorized.


## 13. Post-merge integration record

This section records subsequent integration evidence.
It does not amend the original ratified decision.

- Approved alternative: B2
- Tracking issue: #59 (closed)
- Integrated pull request: #60
- Integration timestamp: 2026-12-21T21:17:00Z
- GREEN commit: `5894932cb9444e14d7f35610761fb4eac9450934`
- Merge commit: `fab2e05830a2b0415fe221e5f5e02a34f1956f2a`
- Validated Git tree: `430b41ff433305e1b029e30fd4755b43d844b83c`

### 13.1. Accountable Human merge authorization

https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/59#issuecomment-7926777312

### 13.2. Verification results

- Permanent PROP-O1 tests: 28/28 PASS.
- Full regression suite: PASS.
- Race detector: PASS.
- Go vet: PASS.
- Official pre-merge CI: SUCCESS (50899154256).
- Official post-merge CI: SUCCESS (50901162389).
- Integrated Git tree equivalence: PASS.
- Acceptance criteria: 20/20 with technical or documentary traceability.

### 13.3. Governance boundaries

All eight documented implementation limitations remain applicable.

Integration does not constitute production authorization,
independent security certification or definitive residual
risk acceptance.

PROP-O2, PROP-O3.2 and PROP-O4 remain outside the
implementation authorization granted by DEC-IMPL-006.
