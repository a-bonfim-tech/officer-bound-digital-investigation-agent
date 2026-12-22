# PROP-O1 — Acceptance Criteria Traceability Matrix

## 1. Metadata

- Date: 2026-12-21
- Governance decision: DEC-IMPL-006
- Approved alternative: B2
- Tracking issue: #59
- Reference commit: 5d0de342d48914ac575287a97062dc6d120ec5d3
- RED commit: 08482d0915b7c913f64fb1c8a65c6e75daf4da41
- Scope: bounded synthetic reference slice
- Status: preliminary local verification
- Final candidate commit: pending
- Official CI: pending
- Merge authorization: not granted
- Production authorization: not granted
- Definitive residual risk acceptance: not granted

## 2. Governance references

- [DEC-IMPL-006](../../governance/decisions/DEC-IMPL-006-distinct-audit-event-identifiers.md)
- [Issue #59](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/59)
- [B2 authorization](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/59#issuecomment-7923715033)
- [O1-F04 complementary authorization](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/59#issuecomment-7925088675)
- [O1-OBS-01 authorization](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/59#issuecomment-7925400137)

## 3. Acceptance criteria

Test names in the table use the prefix TestAuditIdentifiers
unless a complete test name is explicitly provided.

| Criterion | Requirement | Verification reference | Preliminary status |
|---|---|---|---|
| O1-AC-01 | Four distinct identifiers for four successful audit events | SuccessfulFlow | PASS |
| O1-AC-02 | Six distinct identifiers across one successful execution and two rejected replay attempts | AcrossReplayAttempts | PASS |
| O1-AC-03 | No duplicate identifiers when caller identifiers are reused | SharedRegistry, IndependentRequests | PASS |
| O1-AC-04 | No duplicate identifiers under tested concurrent execution | ConcurrentExecutions, RegistryConcurrentCollision | PASS |
| O1-AC-05 | Explicit collision handling | CollisionRecovery, CollisionExhaustion | PASS |
| O1-AC-06 | Fail-closed handling of identifier generation failure before connector invocation | EngineGeneratorFailure, PreInvocationReservation, ReservedBeforeInvoke | PASS |
| O1-AC-07 | Identifier schema compliance | SuccessfulFlow, GovernedObjects, InvalidGeneratedCandidate | PASS |
| O1-AC-08 | Existing replay protection preserved | AcrossReplayAttempts, ReplayOwnershipDuringAuditFailure | PASS |
| O1-AC-09 | Single-instant authorization evaluation preserved | SingleInstant, SingleInstantDuringAuditFailure | PASS |
| O1-AC-10 | Existing regression suite passes | go test ./... -count=1 | PASS |
| O1-AC-11 | Emitted identifiers remain immutable | EmittedIDImmutability | PASS within tested scope |
| O1-AC-12 | Explicitly documented uniqueness and persistence boundaries | DEC-IMPL-006, sections 7 and 11 | Documented |
| O1-AC-13 | Case binding preserved | SuccessfulFlow, IndependentRequests | PASS |
| O1-AC-14 | Request binding preserved | SuccessfulFlow, IndependentRequests | PASS |
| O1-AC-15 | Existing audit event vocabulary preserved | SuccessfulFlow, TestAuditEventTypeForError, baseline diff review | PASS |
| O1-AC-16 | Race detector passes | go test -race ./... -count=1 | PASS |
| O1-AC-17 | Invalid caller identifiers rejected before connector invocation | InvalidCallerInput | PASS |
| O1-AC-18 | Emitted rejection identifiers are syntactically valid | InvalidCallerInput, EarlyDenials | PASS |
| O1-AC-19 | Invalid caller identifiers are not reused in emitted events | InvalidCallerInput | PASS |
| O1-AC-20 | Early rejection auditing remains valid where attributable information and identifier generation are available | EarlyDenials, GovernedObjects, MalformedContext | PASS within tested scope |

## 4. Permanent test inventory

The locally validated candidate contains 28 permanent
PROP-O1 tests distributed across:

- audit_identifiers_test.go
- audit_identifiers_concurrency_test.go
- audit_identifiers_fault_test.go
- audit_identifiers_contract_test.go
- audit_identifiers_precedence_test.go
- audit_identifiers_lifecycle_test.go

Exploratory probes are excluded from the intended
integration change set.

## 5. Historical verification evidence

Local investigation and implementation stages produced
85 SHA-256-verified evidence file entries.

These entries include expected RED-phase failures,
source snapshots, implementation diffs, test logs
and environment metadata.

The historical evidence count is not a count of unique
file contents or successful tests.

A consolidated evidence index and clean-environment
verification remain pending.

## 6. Limitations

This matrix does not establish:

- Absolute cross-process or persistent global uniqueness.
- Persistence of identifier reservations after restart.
- Tamper-proof objects after delivery to consumers.
- Exhaustive coverage of all simultaneous failures.
- Production readiness or full operational compliance.
- Definitive residual risk acceptance.

See DEC-IMPL-006 for the documented implementation
boundaries and complementary dispositions.

## 7. Remaining acceptance gates

- Consolidated evidence traceability.
- Clean-environment verification.
- Final candidate commit identification.
- Official CI verification.
- Separate Accountable Human merge authorization.
- Post-merge validation.
- Final evidence registration.

## 8. Acceptance status

All 20 criteria have preliminary local verification
references or documented implementation support.

This matrix is not a final acceptance certificate.

At the candidate verification stage, formal implementation-cycle
closure remained pending. See the post-merge disposition below.


## Post-merge acceptance disposition

- Governance decision: DEC-IMPL-006.
- Approved alternative: B2.
- Integrated pull request: #60.
- Tracking issue: #59 (closed).
- Permanent PROP-O1 tests: 28/28 PASS.
- Official pre-merge CI: SUCCESS (50899154256).
- Official post-merge CI: SUCCESS (50901162389).
- Integrated Git tree equivalence: PASS.

### Final acceptance classification

- 17 criteria have passing technical verification references.
- O1-AC-11 and O1-AC-20 pass within the explicitly tested scope.
- O1-AC-12 is satisfied through documented uniqueness and
  persistence boundaries.

All 20 criteria have technical or documentary traceability
within the bounded synthetic reference slice.

Production authorization, independent security certification
and definitive residual risk acceptance remain unestablished.
