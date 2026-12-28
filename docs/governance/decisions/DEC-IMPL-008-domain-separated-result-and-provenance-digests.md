# DEC-IMPL-008 — Domain-Separated Result and Provenance Digests

| Field | Value |
|---|---|
| Decision ID | DEC-IMPL-008 |
| Status | Ratified — bounded synthetic implementation authorized |
| Draft date | 2026-12-28 |
| Ratification date | 2026-12-28 |
| Accountable Human | André Luiz Vieira Bonfim |
| Proposal | [PROP-O4](proposals/PROP-O4-domain-separated-result-and-provenance-digests.md), Alternative A |
| Identifier note | Drafted and confirmed under the number DEC-IMPL-007, which was already assigned to PROP-O2 (issue #62, PR #63). Renumbered on 2026-12-28; content unchanged by the renumbering. |
| Tracking issue | [#64](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/64) |
| Authorization record | [Issue #64, comment 8156371532](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/64#issuecomment-8156371532) |
| Pre-change reference | `f1fd9f6f941e726390c28bf7ae7079c44c5a68e5` |
| Scope | ADR_0001_BOUNDED_SYNTHETIC_REFERENCE_SLICE |
| Drafting | AI-assisted; ratified by the Accountable Human |

## 1. Context

PROP-O4 records that `result_digest` and `provenance_digest` use one hashing function without a domain tag. A connector result equal to `[decision_id, operation_id]` therefore makes both digests identical. This was reproduced on the reference commit on 2026-12-28: `ALLOW`, equal digests.

The same probe showed that `result_digest` covers only `result_data`. Changing the connector result status from `SUCCESS` to `FAILURE` leaves the digest unchanged.

## 2. Ratified decision

1. `result_digest = IntegrityDigest(ConnectorResult)`, over the complete validated object.
2. `provenance_digest = IntegrityDigest(ProvenanceRecord)`, with these values:

| Field | Value |
|---|---|
| `producer` | `obdia-reference-slice` |
| `producer_version` | `1` |
| `source_digests` | Digest of the `PolicyDecision`, then digest of the `ConnectorRequest` |
| `prior_link_digest` | `canonical_input_hash`, the digest of the `AuthorizationContext` |
| `created_at` | The single evaluation instant of the flow |

3. The provenance digest is computed **before** connector invocation. If it fails: `DENY`, zero connector calls.
4. If the result digest fails after invocation: `INDETERMINATE_OUTCOME`, `DENY`, no evidence.
5. `digestStrings` is removed.

### Point not settled by PROP-O4

The schema requires `prior_link_digest`, but PROP-O4 does not define its value.

| Option | Value | Assessment |
|---|---|---|
| P1 | `canonical_input_hash` | **Ratified.** Already computed, deterministic, and it links provenance to the authorization context. |
| P2 | Fixed "genesis" constant | Valid format, but it carries no information. |
| P3 | Digest of the previous evidence in the case | Requires new state and ordering; the log in PROP-T1 is intended to cover this. |

## 3. Verifiability

No interface change is needed. A verifier rebuilds the `ProvenanceRecord` from the returned `PolicyDecision`, the submitted `ConnectorRequest`, `canonical_input_hash`, `EvidenceEnvelope.created_at` and the two constants above. The contract must state these constants and the order of `source_digests`.

## 4. Authorized changes

- `internal/referenceslice/engine.go` and tests.
- Contract text (to be reconciled with the contract change in PR #63): definition of both digests. This is a clarification; schema and field formats do not change.
- `canonical-vectors-v1.json`: added golden vectors, computed by the authorized encoder.

Not authorized: schema changes, new dependencies, PROP-O2, PROP-O3.2, PROP-T1, production use.

## 5. Compatibility

Every value of both digests changes. PROP-O4 records that no retained evidence or golden vector contains them. Digests before and after the change are not comparable, although `schema_version` stays `2.0.0`; the contract revision must record the change point.

## 6. Prototype evidence

Local, exploratory, in a disposable copy of the reference commit. Go **1.27.5** on Linux, not the required 1.26.5, so this is an indication and not acceptance evidence. The repository was not modified.

| Check | Before | After |
|---|---|---|
| Digests equal for the crafted result | Yes | No |
| Status change alters `result_digest` | No | Yes |
| Existing test suite | PASS | PASS |
| Race detector | Not run | PASS |
| `go vet`, `gofmt` | Not run | No findings |

## 7. Acceptance criteria

1. Both digests use the contract's domain-separated preimage.
2. The crafted cross-purpose result yields different digests.
3. A change in any `ConnectorResult` field changes `result_digest`.
4. A change in the decision, request, authorization context or time changes `provenance_digest`.
5. A provenance digest failure causes zero connector calls.
6. A result digest failure returns `DENY`, no evidence, and state `INDETERMINATE_OUTCOME`.
7. A test rebuilds `provenance_digest` from the inputs listed in section 3.
8. Golden vectors exist for both digests.
9. The existing suite, race detector and official CI pass on Go 1.26.5.

## 8. Separate finding, not covered here

A well-formed connector result with status `FAILURE` currently produces `ALLOW`, an evidence envelope and `OPERATION_COMPLETED`. This may conflict with I-02 ("evidence requires completed authorized operation"). After this change the digest reflects the status, but the outcome stays the same. It is treated separately in PROP-F1.

## 9. Rollback

Revert the corrective merge and record the reopened finding. No schema migration is involved.

## 10. Authority

On 2026-12-28 the Accountable Human answered "Sim, eu confirmo." to the explicit questions whether to ratify this decision with Alternative A of PROP-O4 and whether `prior_link_digest` takes `canonical_input_hash`.

This authorizes bounded synthetic implementation only. It does not authorize merge, production deployment or definitive residual risk acceptance.

## 11. Implementation note

This section does not amend the ratified decision.

- Implementation baseline: `3860b32268b00937fe399fe44cf9cc955f10f219`, after PROP-O2 (PR #63) and PROP-F2 (PR #67).
- Criteria 5 and 6 cannot be reached with valid inputs, because every object is validated before hashing. They are demonstrated through an unexported, test-only field, `digestFault`, which is `nil` in normal use.
- The golden vectors are `CV-023` and `CV-024`.

## 12. Post-merge integration record

This section does not amend the ratified decision.

- Integrated pull request: #68, 2026-12-28T20:59:42Z
- Authorized candidate: `771f6b240b84d79f30f70fae9b00d2671072206a`
- Merge commit: `5f3782acc10933505f04540d1c2a7e7a76c00617`
- Validated Git tree: `ece53acfae64b563c62310a2ea1c8e4ac8c993d1`
- Merge authorization, including approval of `digestFault`: https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/pull/68#issuecomment-8164110780
- Independent human review: not performed; waived in the merge authorization.
- Official CI: pre-merge SUCCESS (52384024061); post-merge SUCCESS (52384436841).
