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


---

## Complementary evidence consolidation

Reference candidate: 045f5c07732ed7436874551444f2107841a1e84d

Ratification record: Issue #62, comment 7960878339.

The following manifests supplement the historical
evidence index without replacing its original records.

### O2-AC-05

Local evidence directory: `o2-ac05.8T9N1R`

| Artifact | SHA-256 |
|---|---|
| `coverage.out` | `29d41611d375cf1af841aaf20eb56f7292c4984f3a6f95e8da228d20dae0e85a` |
| `coverage-verification.txt` | `8f4f5cf7f5b0aa1d5574837323faacc441d761c0472c6237331427daa16af955` |
| `targeted-test.log` | `255f921c5b30e531d51c2b3d4841d9ed81e5c260c733d615b06eeee2a791fef7` |
| `race-detector.log` | `d4ac51ef80d26cbad6d3d36804ce3ad12b7468470c62ebe27ebaf6ebb1ad4a3e` |
| `outcome_resolution_test.go` | `256a67d29f82c524ffe3f96b586879b0a7b5b80fb385195b9da309cd97e7def2` |
| `environment.txt` | `67a13875f4f50e53e68080ef200e1bd326382ea1449a5cdf64f58982decdeaa9` |

Verified artifacts: 6/6.

### CV-017 containment

Local evidence directory: `o2-ac12.T5w8dU`

| Artifact | SHA-256 |
|---|---|
| `cv017-test.log` | `0c2bd968862fdc001a9c35afe1f30d95f2836becdc79a5f2f90f1e3afce8c58a` |
| `cv017-race.log` | `15cf80d43922cbea8d2e0c4d8dbb52d8858a31db0ea04e2dcf194a1c070ef982` |
| `ac05-preservation.log` | `94e1533134e0af4a7828d1d37507c776fb5d6279b4e178a2968d312ec84f4c44` |
| `outcome_cv017_test.go` | `6e247a80953898de42875485fe9e7e01aa228198a3eed664198563a6c2fb4707` |
| `cv017-vector.json` | `007aeb4c9485617f45f602913581ca5ba7328efa7c50faa08c82dc52d7d658bf` |
| `cv017-verification.txt` | `ea6acbb6aafbc345728ff910aeae346ebb4598bcfaec1f2d7627ac43b8ea4227` |
| `environment.txt` | `03073a0eaba7eddb1966fb09e08b398f3827107a7534a36ebbb1e63b67a2e7c6` |

Verified artifacts: 7/7.

### CV-017 completion

Local evidence directory: `o2-ac12-completion.HvTODJ`

| Artifact | SHA-256 |
|---|---|
| `completion-test.log` | `9480aad8d6323550276615fa3ad9230f980c75f887ceb8f1688c43b4ebb6848d` |
| `completion-race.log` | `79660a59f18cc5199d102d209c549bcd41ad31dc9fa9aeba391b4f26714e5abb` |
| `complementary-regression.log` | `c08008937cbad2f976c613775a95db744caf76fdb831caabcc5988e97d949eff` |
| `outcome_cv017_completion_test.go` | `7ab502b866575ad09e583b93a02aa92e4f3913a8c2b56d5a9ddc09c7b4fd4058` |
| `completion-verification.txt` | `161372748ffd08510c9fd67e5d98bc33189b133e7a20b45d9a0a620264d0745d` |
| `environment.txt` | `7cd502a0378063d49589b091c7cb6efcf5b0285e5e0abba4a6c084865cdd53b4` |

Verified artifacts: 6/6.

### O2-AC-14

Local evidence directory: `o2-ac14.WiZaav`

| Artifact | SHA-256 |
|---|---|
| `DEC-IMPL-003-replay-state-ownership-and-preinvocation-binding-correction.md` | `ecf247758486c84ec737be443050eb56a5aa56e2e7b9daec6ccb91c2357fae5b` |
| `DEC-IMPL-004-single-instant-time-evaluation.md` | `072c0aaa1a49cbc75b493e079c85c70d0b82ca1f1f7649ea5ffec6c89ab5b017` |
| `DEC-IMPL-005-replay-state-transition-enforcement.md` | `35e1ed45806818b7994662f6158d240e76750a1c611e268bda5a130ff74455cb` |
| `DEC-IMPL-006-distinct-audit-event-identifiers.md` | `546e4c4b2741f480e79ebcd76131d6cb663d54a613ef4711d5ae4ba390774d3e` |
| `DEC-IMPL-007-outcome-after-connector-invocation.md` | `307b5f2e3c224250207821f2bc68cb7cc03ae3e5ca0683068c452b15ab5220a5` |
| `semantic-preservation-matrix.md` | `d93f9af5cca62c3ba5cf06e3f82feb978705b2ab4a94992c6f6810367c8754f7` |
| `dec-impl-003.log` | `3687c2f7cf22fe998188895d30452d121400fa9fdd475ed3639f1d7cb2fb583a` |
| `dec-impl-004.log` | `0d207c649ac9771d66f2de5e4d6d9f580572e38f8c954c50b35b5e91a97dd6f6` |
| `dec-impl-005.log` | `ecc17738e11a068c866e8ff505b442797ed502f5017fa13a050e359d2059aec3` |
| `dec-impl-006.log` | `76d80c471e851d06f3667cea114c1b67caf5c617fcb42acbf71ac099859f5654` |
| `dec-impl-007.log` | `cb4a34cc625bcf77f4112e3f912b40b3029092aa053f7bd1d00875ed976be37d` |
| `normative-delta.diff` | `56a0020ed42f2833154eae0e3de7570927c1280faaee72ee135d7e7096344623` |
| `environment.txt` | `fc1167973ba96806f46bd2b1bbbccd9b77c55e8b0ba97224a8cefc1a36fa0627` |
| `functional-integrity.txt` | `bee77d92c02b8e026c9c639f5498360685601d09f1836de64ba6a60d0d897d34` |

Verified artifacts: 14/14.

### Technical disposition

Local evidence directory: `o2-disposition.qcO5wg`

| Artifact | SHA-256 |
|---|---|
| `technical-disposition.md` | `2e8251448bfe43d6c1b637df8958f7106a790250a607eeb0ea37395db69cdf6f` |
| `normative-delta.diff` | `56a0020ed42f2833154eae0e3de7570927c1280faaee72ee135d7e7096344623` |
| `semantic-preservation-matrix.md` | `d93f9af5cca62c3ba5cf06e3f82feb978705b2ab4a94992c6f6810367c8754f7` |
| `environment.txt` | `0b2bc3f3c575e91af94a2fe366023b0eb4f66ee161e8d5e87f466dd6be204030` |

Verified artifacts: 4/4.

### Alternative B authorization

Local evidence directory: `o2-alternative-b.42n85A`

| Artifact | SHA-256 |
|---|---|
| `comments.jsonl` | `9b8d59c42df354de37512e51ea084108d9d1483535423347e69785c76ec600dd` |
| `human-disposition.json` | `2a83da8d1aa6dab7cef33984391c105ad0308e50ed54b2074b3356440d0f4997` |
| `human-disposition.md` | `f9438be53b7fcefc4b8fe63f1093c315bb616fc8d70cc44c0da7a7072f8d9b48` |
| `pull-request.json` | `936d4aab01e8fbab9ee16c5cad61667044fcd31d69bb8bdf1cbc22f575b1b3e8` |
| `environment.txt` | `866171fdf4e276fd91ee65965c2845ec25edca2d16e81b751bb06a4fdcad4757` |

Verified artifacts: 5/5.

### Clarification proposal

Local evidence directory: `o2-cv017-clarification.4lYa0n`

| Artifact | SHA-256 |
|---|---|
| `cv017-clarification-proposal.md` | `fd96d54bca561352810809001e97dfdefadaf989ccad6c6abf724867b871f0e4` |
| `human-disposition.json` | `2a83da8d1aa6dab7cef33984391c105ad0308e50ed54b2074b3356440d0f4997` |
| `cv017-vector.json` | `007aeb4c9485617f45f602913581ca5ba7328efa7c50faa08c82dc52d7d658bf` |
| `technical-disposition.md` | `2e8251448bfe43d6c1b637df8958f7106a790250a607eeb0ea37395db69cdf6f` |
| `environment.txt` | `5ecd847fe3603ec6ecc2504335b1b5b21700f48466728b7d3363a160dba25f5c` |

Verified artifacts: 5/5.

### Independent authorization

Local evidence directory: `o2-cv017-followup.axXI7m`

| Artifact | SHA-256 |
|---|---|
| `followup-test.log` | `ed9c06d7d7331b12e15d116b31644a2f2241e8d90a73b5501e83720ff8f51cbc` |
| `followup-race.log` | `357bc40be8f6b9fa9ce2e4c8fa726f7f4e24db4e81c76753f29c0aa0d40f13f6` |
| `complementary-regression.log` | `e073265627bcfa8706a2125c1fc654f7973826f27ba0731e5e96f91477a6260d` |
| `full-suite.log` | `663aeeb51732074a927aec2724640e167ea9f9e78e6494b1d7bbbe6b2b45b3a6` |
| `full-race.log` | `a3fe574503560f57c5ae58241d3f843eb10380a686e839891c985297a8483c2b` |
| `go-vet.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `gofmt.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `outcome_cv017_followup_test.go` | `5d6c67acaf204beb38d295db88e96e6a3139e4fb6609efa6ee062c8720027615` |
| `followup-verification.md` | `6bacafc9c3c1193c5eb1645c90f91fabec4bbd9f9467172ea2b9d213c989beb6` |
| `environment.txt` | `6090d7cf70dd213c191158d7f64c68685d4380bbe581eccf22c2b51c82b6cb93` |

Verified artifacts: 10/10.

### Human ratification

Local evidence directory: `o2-cv017-ratification.Go4WGh`

| Artifact | SHA-256 |
|---|---|
| `comments.jsonl` | `cb45f426844f53a236c176cf95f5cb93bcd5e22a0737746a5048d5a8ff4c35f3` |
| `human-ratification.json` | `6da02540c1c5b541ca31a681bf89012bc06737bb592ba5edc925d27ac96d4bcf` |
| `human-ratification.md` | `d9d4b0bcde60c0bb878ad62fa03b78db355b3297c476cb9da240f42073cbddf9` |
| `pull-request.json` | `936d4aab01e8fbab9ee16c5cad61667044fcd31d69bb8bdf1cbc22f575b1b3e8` |
| `environment.txt` | `94cbbba3ddad08dcfd5ee6bfec5171ba483f33dadc5ee2681f7bf86653a20f6e` |

Verified artifacts: 5/5.


### Complementary evidence disposition

    COMPLEMENTARY_ARTIFACTS_VERIFIED=62
    FULL_ACCEPTANCE_ESTABLISHED=false
    RESIDUAL_RISK_ACCEPTED=false
    PRODUCTION_DEPLOYMENT_AUTHORIZED=false
    MERGE_AUTHORIZED=false

The complementary evidence supports proposed
reclassification of O2-AC-05, O2-AC-12 and O2-AC-14.

The ratified CV-017 clarification remains limited
to the bounded synthetic reference slice.

SHA-256 verification establishes artifact integrity
relative to recorded digests, not independent
authentication of provenance.

The consolidated candidate requires final verification.


---

## Final acceptance evidence

Accepted candidate: 12d6d48514f638164ebae652038a2ce37becfbca

Accepted Git tree: 3548e4222677056ee9e075bdc4e88fd372b9560d

Official CI run: 51125365335.

Formal acceptance: Issue #62, comment 7961311458.

### Publication reconciliation

Local evidence directory: `o2-publication-reconciliation.acTX3j`

| Artifact | SHA-256 |
|---|---|
| `remote-head.txt` | `394cf517140446b9bf3f8a15996705c37f6b746842104021a43b6e7d438194fe` |
| `pull-request.json` | `9f781bdaa9b924ebbce8c22a50cdefe7c820f0502eba94d6e813121c8970e4d6` |
| `ci-inventory.json` | `261323c538eb24c20dd66dd2c2ba5b2e78e5701f81a8eb0ab58460510e54fd96` |
| `environment.txt` | `c503733e1bea53c3000cbe298f97283cac2d53ffdedb8f5064d064fd02f85854` |

Verified: 4/4.

### Consolidated candidate CI

Local evidence directory: `o2-consolidated-ci.YLu6Hp`

| Artifact | SHA-256 |
|---|---|
| `ci-run.json` | `76340139d4d075dd0b8a01f1fe0920a2f0265121a0d613cbb0f06b0cafb6ac63` |
| `ci-run.log` | `fe21fb0cb1284559b80f0f76f009c1e7dd750f0a568304427b48bfbad515822c` |
| `pull-request.json` | `3315f072aa09e6851a8478c0608b53eb7de26cdbea66c18b9b706b1d4571f8f6` |
| `remote-head.txt` | `394cf517140446b9bf3f8a15996705c37f6b746842104021a43b6e7d438194fe` |
| `ci-verification.md` | `4284d465214a7ed2703b46222fe0f1bac9173b6aa0fcb0dcaec427be2ab0aaa6` |
| `environment.txt` | `5ed66d95337a33388123a1298b2ef88f46b09b7b0500bfdae068eff21dee7046` |

Verified: 6/6.

### Final accountable human acceptance

Local evidence directory: `o2-final-acceptance.QQn8xO`

| Artifact | SHA-256 |
|---|---|
| `comments.jsonl` | `22bc2f076421981027af273dc1295e71568d5126e8fbcefe995c907dcc7a0001` |
| `human-acceptance.json` | `05ee9ed8f2caf7f7b7c20ab759e7c37753e751013bb1f2e8f094a08ef3d9c3c4` |
| `human-acceptance.md` | `461427bef27cc8b4418d412549063a71c01e4fd54702f6c675c137d565a56192` |
| `pull-request.json` | `9f781bdaa9b924ebbce8c22a50cdefe7c820f0502eba94d6e813121c8970e4d6` |
| `remote-head.txt` | `394cf517140446b9bf3f8a15996705c37f6b746842104021a43b6e7d438194fe` |
| `environment.txt` | `ebce14de11e5fe21c7543cac4dc3cccaade1d825c741d5f73482b11357dbeff7` |

Verified: 6/6.


### Final evidence disposition

    ADDITIONAL_ARTIFACTS_VERIFIED=16
    ACCEPTANCE_CRITERIA_PASS=16
    BOUNDED_SYNTHETIC_ACCEPTANCE_ESTABLISHED=true
    RESIDUAL_RISK_ACCEPTED=false
    PRODUCTION_DEPLOYMENT_AUTHORIZED=false
    MERGE_AUTHORIZED=false

These records supplement the historical evidence index.

SHA-256 verification establishes integrity relative
to recorded digests, not independent authentication
of provenance.

The accepted candidate and subsequent documentary
integration candidate must remain distinguishable.


## Final integration evidence

| Reference | Identifier |
|---|---|
| Reference baseline | `f1fd9f6f941e726390c28bf7ae7079c44c5a68e5` |
| First accepted candidate | `12d6d48514f638164ebae652038a2ce37becfbca` |
| Authorized candidate | `2001c29e9ea25e8617b507dba345d86a80d5503e` |
| Final merge commit | `17e556ff248c86903d5485c47c2e7860f18ade00` |
| Validated Git tree | `34f2872d07e3247d0c9e0d96695dace7195f0c83` |

- Merge authorization:
  https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/62#issuecomment-8156755657
- Official pre-merge CI:
  https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/actions/runs/52334785049
- Official post-merge CI:
  https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/actions/runs/52336262714

Historical evidence manifests retain their original commit
identities and verification scope.
