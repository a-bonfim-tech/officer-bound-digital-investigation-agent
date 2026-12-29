# Decision Proposals

Proposal documents are **not independently normative**.
Ratified decisions govern authorized implementation and
integration within their explicitly defined scope. Proposal documents analyse open findings and offer alternatives for the Accountable Human to decide. No proposal here changes a contract, invariant, ADR, schema or implementation. Each one becomes effective only through a separate decision record ratified by the Accountable Human (`IMP-REQ-205`), followed by a separately reviewed implementation.

| Proposal | Finding | Contract area | Status |
|---|---|---|---|
| [PROP-O1](PROP-O1-distinct-audit-event-identifiers.md) | Success audit events share one `audit_event_id` | Identifier uniqueness | B2 ratified under DEC-IMPL-006; integrated through PR #60 |
| [PROP-O2](PROP-O2-outcome-after-connector-invocation.md) | `DENY` reported after one connector call | I-03, error contract | A2 ratified under DEC-IMPL-007; integrated through PR #63 |
| [PROP-O3](PROP-O3-append-only-replay-lifecycle.md) | Replay record updated in place | Storage and persistence | O3.1 integrated under DEC-IMPL-005 R2; O3.2 pending |
| [PROP-O4](PROP-O4-domain-separated-result-and-provenance-digests.md) | Result/provenance digests not domain-separated | Canonicalization and integrity | A ratified under DEC-IMPL-008; integrated through PR #68 |
| [PROP-F1](PROP-F1-connector-reported-failure.md) | Connector-reported failure processed as success | I-02, connector result | D phase 1 ratified under DEC-IMPL-010; integrated through PR #70; phase 2 undecided |
| [PROP-F2](PROP-F2-authorization-snapshot.md) | Evidence can cite an authorization that was not evaluated | I-08, ALLOW binding | A ratified under DEC-IMPL-009; integrated through PR #67 |
| [PROP-X1](PROP-X1-single-instant-time-evaluation.md) | Validity uses a second clock reading | Freshness and validity | Integrated under DEC-IMPL-004 |

Findings O1–O4 were recorded in `DEC-IMPL-003`; X1 in the OBDIA completion report of 2026-11-28; F1 in Issue #69; F2 in Issue #66. Contract references are to `docs/governance/contracts/REFERENCE_SLICE_SECURITY_DATA_CONTRACTS.md` (`OBDIA-CONTRACT-RS-001` v2.0.0) at commit `578b4a12ef4a0d86b3142997a24faf68f3c75802`.
