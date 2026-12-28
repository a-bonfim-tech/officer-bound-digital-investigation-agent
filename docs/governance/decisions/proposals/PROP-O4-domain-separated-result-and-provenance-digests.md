# PROP-O4 — Domain-Separated Result and Provenance Digests

| Field | Value |
|---|---|
| Status | `Proposed — not effective` |
| Date | 2026-11-28 |
| Finding | O4 (`DEC-IMPL-003`) |
| Decision owner | André Luiz Vieira Bonfim (Accountable Human) |

## Finding

`digestStrings` computes both `result_digest` (over the connector result data) and `provenance_digest` (over `[decision_id, operation_id]`) as SHA-256 of the values joined by 0x00 separators, with no domain tag. Governed-object digests (`IntegrityDigest`) use the domain-separated preimage of the contract.

## Affected contract clauses

- `HASH_ALGORITHM=SHA-256` (line 37) and the "Canonicalization and Integrity" section (lines 203–216): SHA-256 input is `ASCII("OBDIA") || 0x00 || uint16be(len(object_type)) || … || canonical_bytes`.
- The contract does not specify how `result_digest` and `provenance_digest` are computed. The schema defines `ProvenanceRecord` (`producer`, `producer_version`, `source_digests`, `prior_link_digest`, `created_at`), which the engine does not use.

## Implementation and tests

- `engine.go`: `digestStrings`; evidence assembly in `Execute`.
- No test fixes the value of either digest. `TestAC01…` tampers with `result_digest` only to check envelope integrity. No retained evidence file or golden vector contains these digests.

## Implications

Because `NonEmptyASCII` excludes 0x00, the encoding is injective within one purpose. Across purposes it is not: connector result data equal to `[decision_id, operation_id]` yields `result_digest == provenance_digest` (confirmed by a probe test on 2026-11-28 in a disposable copy: the engine returned ALLOW with equal digests). The two fields are therefore not independent evidence.

## Alternatives

| Option | Description | Compatibility |
|---|---|---|
| A | `result_digest = IntegrityDigest(validated ConnectorResult)`; `provenance_digest = IntegrityDigest(ProvenanceRecord)` with `source_digests` = digests of the policy decision and the connector request. | Uses the existing governed preimage and the existing schema object. Both digest values change; nothing retained depends on them. |
| B | Keep `digestStrings` but prefix distinct domain tags (`"OBDIA-RESULT-DATA"`, `"OBDIA-PROVENANCE"`) and length-prefix each value. | Smaller change; adds a second hashing scheme to specify and test. |
| C | Document the current construction in the contract as-is. | Leaves the cross-purpose collision. |

**Recommendation:** A, with golden vectors added to `canonical-vectors-v1.json` once computed by the authorized encoder.

## Acceptance criteria

1. Both digests are computed through the contract's domain-separated preimage.
2. No input makes `result_digest` equal `provenance_digest` by construction.
3. Golden vectors exist for both digests and are computed, not invented.

## Required regression tests

- Cross-purpose collision test: result data `[decision_id, operation_id]` must not produce equal digests (equal today).
- Golden-vector tests for both digests.
- Envelope integrity test still detects tampering.

## Subsequent governance disposition

Alternative A was ratified on 2026-12-28 through [DEC-IMPL-008](../DEC-IMPL-008-domain-separated-result-and-provenance-digests.md) and [Issue #64](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/64). The content above is retained as the historical proposal.
