# PROP-F2 — Evidence Must Cite the Evaluated Authorization

| Field | Value |
|---|---|
| Status | `Proposed — not effective` |
| Date | 2026-12-28 |
| Finding | F2 (new; identifier provisional) |
| Reviewed baseline | `17e556ff248c86903d5485c47c2e7860f18ade00` |
| Decision owner | André Luiz Vieira Bonfim (Accountable Human) |
| Drafting | AI-assisted draft; requires human review |

## Finding

`Execute` receives the grant and the delegation as pointers. It evaluates them before the connector call and reads them **again** afterwards to build the evidence envelope. If the objects change in between, the decision and the evidence cite different authorizations.

| Case | Change during the connector call | Observed on the baseline |
|---|---|---|
| F2-01 | Grant identifier replaced by another valid one | `ALLOW`; policy cites grant `…01`, evidence cites `…99` |
| F2-02 | Delegation identifier replaced by another valid one | `ALLOW`; policy cites delegation `…01`, evidence cites `…99` |
| F2-03 | Grant identifier replaced by a malformed one | `DENY`, `VALIDATION_ERROR`, although the authorization was valid |
| F2-04 | Connector changes `result_data` after `Execute` returned | The released result changes; its digest no longer matches |

F2-01 and F2-02 pass every existing validation. The envelope is well-formed and its integrity digest is valid.

## Affected requirements and contract clauses

- `I-08`: untrusted content cannot mutate authority.
- Contract, "Policy Decision and ALLOW Binding": every `ALLOW` binds the authorization grant and delegation, and is not transferable.
- The governing invariant is **not** violated: no connector call happened without a valid authorization.

## Implications and limits

The evidence would attribute an operation to an authorization that was never evaluated. That affects the link between human authority and evidence, which is the purpose of OBDIA.

The change requires code in the same process that holds the same pointers: an in-process connector or concurrent caller code. The local mock does not do this. External exploitability is not established.

## Alternatives

| Option | Description | Compatibility |
|---|---|---|
| A | Copy grant, delegation and capability, including their lists, before validation. Copy `result_data` before validating it. | No interface, schema or contract change. |
| B | Build the evidence from the already recorded `PolicyDecision`. | Smaller change. Fixes F2-01 to F2-03, but not F2-04 or later re-reads. |
| C | Change `FlowInput` to hold values instead of pointers. | Breaking interface change; lists would still be shared. |

**Recommendation:** A.

## Dependency: O2-AC-05

The test for the ratified criterion O2-AC-05 (`TestO2ResolutionInvalidEvidenceAfterInvocation`) creates its fault through exactly this defect: the connector corrupts the shared grant. With Option A that fault can no longer reach the evidence, and the test fails with `ALLOW`.

The criterion stays valid, but its test needs another way to inject the fault. The prototype adds an unexported field, `evidenceFault`, to `Engine`. It is `nil` in normal use and follows the existing fault fields of `ReservationStore`.

Consequences to accept explicitly:

- The engine gains a test-only branch.
- The committed test file no longer matches the digest in the PROP-O2 evidence index. That entry stays as a historical record; new evidence must be added, not substituted.

## Prototype evidence

Local and exploratory. Go **1.27.5** on Linux, not the required 1.26.5: an indication, not acceptance evidence. The repository was not modified.

| Check | Before | After |
|---|---|---|
| F2-01 to F2-04 | FAIL (defect reproduced) | PASS |
| O2-AC-05 with the original test | PASS | FAIL, as described above |
| O2-AC-05 with the adapted test | — | PASS |
| Full suite, race detector, `go vet`, `gofmt` | — | PASS |

## Acceptance criteria

1. Policy and evidence always cite the same grant and delegation, and they are the evaluated ones.
2. Changes to grant, delegation, capability or their lists during or after the call have no effect on the outcome.
3. Changes to connector-owned `result_data` after the call have no effect on the released result.
4. O2-AC-05 is still demonstrated end to end.
5. `evidenceFault` is not exported and is not set outside tests.
6. No interface, schema, contract or replay-transition change.
7. The existing suite, race detector and official CI pass on Go 1.26.5.

## Known limitation

The copy itself is not protected against another goroutine writing at the same moment. Callers must not modify the input while `Execute` starts. The contract or package documentation should state this.

## Relationship to other decisions

- **DEC-IMPL-008 (#64) and PROP-F1:** F2 should be integrated first. Their prototypes change adjacent lines and must be rebased; the DEC-IMPL-008 prototype currently conflicts.
- **PROP-T1:** a log would preserve wrong attributions permanently, so F2 must precede it.
- **Connector panic:** separate open finding, not covered here.

## Decision required

Ratify Option A, including the `evidenceFault` injection point for O2-AC-05, and authorize bounded synthetic implementation?

## Subsequent governance disposition

Option A, including the `evidenceFault` injection point, was ratified on 2026-12-28 through [DEC-IMPL-009](../DEC-IMPL-009-authorization-snapshot.md) and [Issue #66](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/66). The content above is retained as the historical proposal.
