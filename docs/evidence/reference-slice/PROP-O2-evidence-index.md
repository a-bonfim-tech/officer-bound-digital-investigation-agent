# PROP-O2 — Evidence Index

## 1. Verification metadata

- Date: 2026-12-22
- Proposal: PROP-O2
- Approved alternative: A2
- Governance decision: DEC-IMPL-007
- Tracking issue: #62
- Authorization comment: 7958956852
- Scope: ADR_0001_BOUNDED_SYNTHETIC_REFERENCE_SLICE
- Reference baseline: f1fd9f6f941e726390c28bf7ae7079c44c5a68e5
- Verified candidate: 0e80aad890023d66025113040a045badc4d14b38

## 2. Evidence provenance

The original experimental evidence and subsequent
regression evidence are retained separately.

The regression evidence was collected before the
regression test source was committed.

The preserved test source was subsequently compared
byte-for-byte against the committed test source.

The evidence index records verified SHA-256 digests.
It does not embed the underlying local artifacts.

## Original experimental evidence

Local evidence directory: `o2-baseline.Ro3w3f`

| Artifact | SHA-256 |
|---|---|
| `o2_outcome_probe_test.go` | `38965d4ba2a76483f37030631ad4e4d03eba31f0bffbe7487174dcc3a4a95b02` |
| `probe-output.log` | `8e7546a6a083ed02db6b7ff319d0ff180bc66589bb1565248db11a49fede1fdd` |
| `probe-race.log` | `3a4089d74448d69e27f651f1fc7192e5dd5360911cd72e7ab747cd055e67ee39` |
| `environment.txt` | `7a4488e43d4fd7bfe7d50861093ebc6226066ce38419d01a4c91370f79e7ca98` |

Verified artifacts: 4/4.

## Regression verification evidence

Local evidence directory: `o2-regression.BBXtTD`

| Artifact | SHA-256 |
|---|---|
| `full-suite.log` | `95e07826bdf8ab9bec6e96dd66d106cad7d006517cc5fe3fd714b6197edb545d` |
| `functional-integrity.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `git-diff-check.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `go-vet.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `gofmt.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `o1-regression.log` | `44cefef8214465e6bd127f7a85a60476073b4a6facf864b5038a35debb4713b6` |
| `o2-regression.log` | `b125c908c8c9afb6b2124028c53ea9e31a363e3aeaa3f6c7a2dc2981b570c40f` |
| `race-detector.log` | `0fef0c2ca61a8cc8a39535d1695d2dcc8d19109a2112a9720347beef5a8a5aa0` |
| `replay-regression.log` | `66005fbf5f56ed76e0fe62bfc02ffc1231d24a13fe9c1717deb3e3f780935134` |
| `outcome_semantics_test.go` | `c3baf1093bf5b3d07d14baa71d18b857da556c9ee755d00022c7a79355357104` |
| `normative-amendment.diff` | `58cef766fa71992932683a3a96801edfe594a0e838241c9657116a92041dac12` |
| `environment.txt` | `289bb54306d73459bf39fce147f57049ce574528950e35dc2c8fe8293fc78fba` |
| `exit-codes.txt` | `ab8f3c5d650349d5cd7d31cf080c86e671b5269bdb23fe9e1c7cb1adf04f93b2` |

Verified artifacts: 13/13.

## Governance reconciliation

The following dependencies remain applicable:

- DEC-CONTRACT-001
- DEC-SPEC-001
- DEC-IMPL-003
- DEC-IMPL-004
- DEC-IMPL-005 R2
- DEC-IMPL-006
- DEC-IMPL-007

Previous governance decision files remain unchanged.

The effective normative amendment is restricted to I-03.

The functional implementation, existing interfaces,
JSON schemas and replay transition relation remain
unchanged relative to the reference baseline.

The regression suite, race detector and static
analysis passed.

Preservation of previous files and regression behavior
supports O2-AC-14 but does not independently resolve
every outstanding semantic verification limitation.

## Outstanding limitations

- O2-AC-05: PARTIAL.
- O2-AC-12: PARTIAL.
- O2-AC-14: final semantic disposition pending.

No complete end-to-end demonstration of the
post-invocation invalid-evidence branch is established.

Complete CV-017 follow-up containment is not established.

Durable and cross-process replay protection,
automatic recovery and production readiness
are not demonstrated.

## Evidence disposition

    EXPERIMENTAL_ARTIFACTS_VERIFIED=4
    REGRESSION_ARTIFACTS_VERIFIED=13
    TOTAL_ARTIFACTS_VERIFIED=17
    FULL_ACCEPTANCE_ESTABLISHED=false
    RESIDUAL_RISK_ACCEPTED=false
    PRODUCTION_DEPLOYMENT_AUTHORIZED=false
    MERGE_AUTHORIZED=false

SHA-256 verification establishes correspondence
with the recorded digests, not independent
authentication of evidence provenance.

This index does not authorize integration,
production deployment or residual risk acceptance.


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
