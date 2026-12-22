# PROP-O1 — Consolidated Evidence Index

## 1. Metadata

- Governance decision: DEC-IMPL-006
- Approved alternative: B2
- Tracking issue: #59
- Scope: bounded synthetic reference slice
- Local reverification timestamp: 2026-12-21T20:53:33.855942+00:00
- Historical manifests: 13
- Historical evidence entries: 85
- SHA-256 mismatches: 0
- Status: locally verified; integration pending

## 2. Governance references

- [DEC-IMPL-006](../../governance/decisions/DEC-IMPL-006-distinct-audit-event-identifiers.md)
- [Issue #59](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/59)
- [Acceptance matrix](PROP-O1-acceptance-matrix.md)

Human authorization records in Issue #59:

- B2: comment 7923715033
- O1-F04 complementary disposition: comment 7925088675
- O1-OBS-01: comment 7925400137

## 3. Historical evidence inventory

| Evidence group | Verified entries |
|---|---:|
| `o1-f04-green.zXlzy8` | 11/11 |
| `o1-f04.79ufQD` | 6/6 |
| `o1-global.rdkks8` | 3/3 |
| `o1-green-initial.U8kf9B` | 8/8 |
| `o1-green-regression.qhnINz` | 7/7 |
| `o1-green6b-permanent.6iaPfU` | 12/12 |
| `o1-green6b.KaNww7` | 6/6 |
| `o1-green6c.g98oys` | 14/14 |
| `o1-invalid.oljc93` | 3/3 |
| `o1-red1.TTQz3r` | 3/3 |
| `o1-red2a.eKTg7b` | 3/3 |
| `o1-red2c.8ZeqZK` | 6/6 |
| `o1.7PryFH` | 3/3 |
| **Total** | **85/85** |

## 4. SHA-256 evidence register

| ID | Evidence group | File | SHA-256 |
|---|---|---|---|
| E-O1-001 | `o1-f04-green.zXlzy8` | `audit_identifiers.go` | `541572e6f21a5e3cac9b14e58e2164b8712e82288a2d230643d8c46469eefbb1` |
| E-O1-002 | `o1-f04-green.zXlzy8` | `engine.go` | `9ac3f6ceef706af016b8b797c3473edcd72cddb37327860e465d259d8b8bf10c` |
| E-O1-003 | `o1-f04-green.zXlzy8` | `audit_identifiers_contract_test.go` | `cc329a4a3b66280bfe1484be11a0c96709cf1ddd68abe2b10d8d8b3836fb6ef8` |
| E-O1-004 | `o1-f04-green.zXlzy8` | `implementation.diff` | `38c236c3f366d07b992e08a709380d6680e1580794635cfe1471d53fd1754272` |
| E-O1-005 | `o1-f04-green.zXlzy8` | `prop-o1-tests.log` | `6d984c9ae68e83e7fb5c67ec9d47b271bd26e5959a5abe3310fde510519d070d` |
| E-O1-006 | `o1-f04-green.zXlzy8` | `full-suite.log` | `79ceede9d6c16c62118512d3a694d8ce3a64473f2bb7f36bf769356f05eb8ba4` |
| E-O1-007 | `o1-f04-green.zXlzy8` | `race-detector.log` | `6e60736952fb243f81f6aa5aa3f39d7dc666d18b9bf573878d6c804c7d5d1414` |
| E-O1-008 | `o1-f04-green.zXlzy8` | `go-vet.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| E-O1-009 | `o1-f04-green.zXlzy8` | `git-diff-check.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| E-O1-010 | `o1-f04-green.zXlzy8` | `gofmt.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| E-O1-011 | `o1-f04-green.zXlzy8` | `environment.txt` | `7feae889c930aa992d304f2dac78bf25617836bfe9587adbec793fbc51166361` |
| E-O1-012 | `o1-f04.79ufQD` | `audit_identifiers_contract_test.go` | `537a652fd0561853fd233679250fba1db969a6c418b29ce413352c4f426e1bd6` |
| E-O1-013 | `o1-f04.79ufQD` | `audit_identifiers.go` | `541572e6f21a5e3cac9b14e58e2164b8712e82288a2d230643d8c46469eefbb1` |
| E-O1-014 | `o1-f04.79ufQD` | `engine.go` | `06f63bfe2985acff0a39d44d24283912546bcc2560dd1f8f0bb8340a4c694465` |
| E-O1-015 | `o1-f04.79ufQD` | `implementation.diff` | `d3867474ec3b927b6f159d531ce51fb435bbe3e1417bea7e582d7a155f979507` |
| E-O1-016 | `o1-f04.79ufQD` | `green6a-output.log` | `cbcfcb43a4aabc454d4092f5b81dfa3b9a6d4a5b3deaa67450aa6615581189f7` |
| E-O1-017 | `o1-f04.79ufQD` | `environment.txt` | `10a687149ab0d7f0c222356eb0afd5a2ef5b21583062cfc6bb5a420f546d1945` |
| E-O1-018 | `o1-global.rdkks8` | `o1_global_probe_test.go` | `9143311d289c659766cca775d1c2e8b4ac599150a0b557f5dd9c61909cf854d7` |
| E-O1-019 | `o1-global.rdkks8` | `global-probe-output.log` | `bcf4e7a285ae92ea5d8748327dbcc79e3eadeae49dcedf7f79cd4bfd6d07892c` |
| E-O1-020 | `o1-global.rdkks8` | `environment.txt` | `2405a59ccc080e82ba48ecb5fb099bff86827a9008ec8c37da46be4e13a7911b` |
| E-O1-021 | `o1-green-initial.U8kf9B` | `audit_identifiers.go` | `541572e6f21a5e3cac9b14e58e2164b8712e82288a2d230643d8c46469eefbb1` |
| E-O1-022 | `o1-green-initial.U8kf9B` | `engine.go` | `06f63bfe2985acff0a39d44d24283912546bcc2560dd1f8f0bb8340a4c694465` |
| E-O1-023 | `o1-green-initial.U8kf9B` | `audit_identifiers_test.go` | `91a16f88d45687970ddc98b8271ad85f7392b6818d75b4944457a2cfc8d52e38` |
| E-O1-024 | `o1-green-initial.U8kf9B` | `audit_identifiers_concurrency_test.go` | `49b641610c22cfea06c763a4f37e5e8fb5d4932d6637c2e88b7aef931ed4ab22` |
| E-O1-025 | `o1-green-initial.U8kf9B` | `audit_identifiers_fault_test.go` | `fdcb7deabdd7293a2ae9b1882078ff016c6630219c7bd2ce60a1d561dbc4a673` |
| E-O1-026 | `o1-green-initial.U8kf9B` | `green-implementation.diff` | `d3867474ec3b927b6f159d531ce51fb435bbe3e1417bea7e582d7a155f979507` |
| E-O1-027 | `o1-green-initial.U8kf9B` | `green-output.log` | `7b7e26850bcf2b07c9bac691bd592549718c979f04d815b12ee8ca83e3e90c7d` |
| E-O1-028 | `o1-green-initial.U8kf9B` | `environment.txt` | `6bdc02539b6b0b9ed7173727a88520c16eb86145685c920305d9aa26d86258a8` |
| E-O1-029 | `o1-green-regression.qhnINz` | `full-suite.log` | `66e42df1ba63b4a6f306fa0ce2e370679d08ceaad190523bdb2a2dc6121e7fd2` |
| E-O1-030 | `o1-green-regression.qhnINz` | `race-detector.log` | `edfd7368456b63ed7629bd24890bc085c1a6e1df1d501a2c6e13d2e641c56604` |
| E-O1-031 | `o1-green-regression.qhnINz` | `go-vet.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| E-O1-032 | `o1-green-regression.qhnINz` | `gofmt.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| E-O1-033 | `o1-green-regression.qhnINz` | `git-diff-check.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| E-O1-034 | `o1-green-regression.qhnINz` | `implementation.diff` | `d3867474ec3b927b6f159d531ce51fb435bbe3e1417bea7e582d7a155f979507` |
| E-O1-035 | `o1-green-regression.qhnINz` | `environment.txt` | `c8e56898871ad96c6fe9af66706c0097bd077ef5c193d96475c412276e74ef03` |
| E-O1-036 | `o1-green6b-permanent.6iaPfU` | `audit_identifiers.go` | `541572e6f21a5e3cac9b14e58e2164b8712e82288a2d230643d8c46469eefbb1` |
| E-O1-037 | `o1-green6b-permanent.6iaPfU` | `engine.go` | `9ac3f6ceef706af016b8b797c3473edcd72cddb37327860e465d259d8b8bf10c` |
| E-O1-038 | `o1-green6b-permanent.6iaPfU` | `audit_identifiers_contract_test.go` | `cc329a4a3b66280bfe1484be11a0c96709cf1ddd68abe2b10d8d8b3836fb6ef8` |
| E-O1-039 | `o1-green6b-permanent.6iaPfU` | `audit_identifiers_precedence_test.go` | `c0923e40555e41516da91cab55848abea660959d49369e136d24e944c18c7584` |
| E-O1-040 | `o1-green6b-permanent.6iaPfU` | `implementation.diff` | `38c236c3f366d07b992e08a709380d6680e1580794635cfe1471d53fd1754272` |
| E-O1-041 | `o1-green6b-permanent.6iaPfU` | `prop-o1-tests.log` | `4e288bd71e85acb35ca8cc85641361fd5f9de5d6e947ce64d4c410ed8bc522f5` |
| E-O1-042 | `o1-green6b-permanent.6iaPfU` | `full-suite.log` | `725caf8c52ddd7a078b7b47d5b85be2d71b72744845dfdf96ebab2f6c9118066` |
| E-O1-043 | `o1-green6b-permanent.6iaPfU` | `race-detector.log` | `4599803a91d6bcdf8915bc1eda9199904f5802b8a7c376d242fc8a930d84bd66` |
| E-O1-044 | `o1-green6b-permanent.6iaPfU` | `go-vet.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| E-O1-045 | `o1-green6b-permanent.6iaPfU` | `git-diff-check.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| E-O1-046 | `o1-green6b-permanent.6iaPfU` | `gofmt.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| E-O1-047 | `o1-green6b-permanent.6iaPfU` | `environment.txt` | `9765dbac2b7ca5c0d0061f502d754f221e990ac7472e8b2c74bfa2ec1992e23a` |
| E-O1-048 | `o1-green6b.KaNww7` | `o1_precedence_probe_test.go` | `d14e81784828bfd919cddac3d55aa0c0de82aec79e7fd84eef26b95c8c875b99` |
| E-O1-049 | `o1-green6b.KaNww7` | `audit_identifiers.go` | `541572e6f21a5e3cac9b14e58e2164b8712e82288a2d230643d8c46469eefbb1` |
| E-O1-050 | `o1-green6b.KaNww7` | `engine.go` | `9ac3f6ceef706af016b8b797c3473edcd72cddb37327860e465d259d8b8bf10c` |
| E-O1-051 | `o1-green6b.KaNww7` | `implementation.diff` | `38c236c3f366d07b992e08a709380d6680e1580794635cfe1471d53fd1754272` |
| E-O1-052 | `o1-green6b.KaNww7` | `precedence-probe.log` | `9285e0bc77becba5329bf0e1d0bd2149395b2c787e236ba03cb1305d1aee660c` |
| E-O1-053 | `o1-green6b.KaNww7` | `environment.txt` | `0aea556e2c66375a267841a5c60a20c94001d497ce5a0c8427268ad0433c0d49` |
| E-O1-054 | `o1-green6c.g98oys` | `audit_identifiers.go` | `541572e6f21a5e3cac9b14e58e2164b8712e82288a2d230643d8c46469eefbb1` |
| E-O1-055 | `o1-green6c.g98oys` | `engine.go` | `9ac3f6ceef706af016b8b797c3473edcd72cddb37327860e465d259d8b8bf10c` |
| E-O1-056 | `o1-green6c.g98oys` | `audit_identifiers_contract_test.go` | `cc329a4a3b66280bfe1484be11a0c96709cf1ddd68abe2b10d8d8b3836fb6ef8` |
| E-O1-057 | `o1-green6c.g98oys` | `audit_identifiers_precedence_test.go` | `c0923e40555e41516da91cab55848abea660959d49369e136d24e944c18c7584` |
| E-O1-058 | `o1-green6c.g98oys` | `audit_identifiers_lifecycle_test.go` | `11af2ee042072c27b9b573c255bc29fc5a2d42b38c0011b934270b0d7a25de3f` |
| E-O1-059 | `o1-green6c.g98oys` | `implementation.diff` | `38c236c3f366d07b992e08a709380d6680e1580794635cfe1471d53fd1754272` |
| E-O1-060 | `o1-green6c.g98oys` | `lifecycle-tests.log` | `db7100c4f7e94ceeb04ee229907ed77e769322bbbacb2078f94c6337cece38f3` |
| E-O1-061 | `o1-green6c.g98oys` | `prop-o1-tests.log` | `a1728ae5c9f557620cef27804e2f7d211d2791b8622b22255eb9c7536697b7d9` |
| E-O1-062 | `o1-green6c.g98oys` | `full-suite.log` | `dcaa0cfb9c38b8e7cc523e85842b03c9c446f8a1430a2221959926beb33424f8` |
| E-O1-063 | `o1-green6c.g98oys` | `race-detector.log` | `a3b5f48fca56376b66eaeec8f4553393f36520196281f577277a0db7967d1a59` |
| E-O1-064 | `o1-green6c.g98oys` | `go-vet.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| E-O1-065 | `o1-green6c.g98oys` | `git-diff-check.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| E-O1-066 | `o1-green6c.g98oys` | `gofmt.log` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| E-O1-067 | `o1-green6c.g98oys` | `environment.txt` | `aa8af6c19cf3c55c89f90c65f6c86e8b6cdb6167a1155797a6d8d0f1e2f4fe07` |
| E-O1-068 | `o1-invalid.oljc93` | `o1_invalid_id_probe_test.go` | `10407c6268c4093820d7a2168746124225fb949634736b05728242d4298ac8dc` |
| E-O1-069 | `o1-invalid.oljc93` | `invalid-id-probe-output.log` | `e441a758e7c00a1a94778984b59f1c25aa804ea8683433dce08d8b6037dedbec` |
| E-O1-070 | `o1-invalid.oljc93` | `environment.txt` | `cd5083d238cee4fcae40e6bbf50daf80e64aa86af62fb621abb0f618925f5497` |
| E-O1-071 | `o1-red1.TTQz3r` | `audit_identifiers_test.go` | `91a16f88d45687970ddc98b8271ad85f7392b6818d75b4944457a2cfc8d52e38` |
| E-O1-072 | `o1-red1.TTQz3r` | `red1-output.log` | `545b9771e833c490d6efae0553d0a9619580e6f29569577a832084cd83a3c0ae` |
| E-O1-073 | `o1-red1.TTQz3r` | `environment.txt` | `d8008c63d5b31be8b86f4b6ba56e4261a12f60c2da48592ab7639a1de0fc4423` |
| E-O1-074 | `o1-red2a.eKTg7b` | `audit_identifiers_concurrency_test.go` | `52eb2ce4eaa861c454453c5d00b271a153c0f967fab26552996ab943bb6ff0e7` |
| E-O1-075 | `o1-red2a.eKTg7b` | `red2a-output.log` | `9f7896a7af6d6a5bfb46aafe562a5da1f3b66bc0727ce79b13d61d82dc5b7e73` |
| E-O1-076 | `o1-red2a.eKTg7b` | `environment.txt` | `ef92a1e6febbf67f6e9eaed533aba4a7b479bdf3a88e80d837fdeaa90c96df7c` |
| E-O1-077 | `o1-red2c.8ZeqZK` | `audit_identifiers_fault_test.go` | `fdcb7deabdd7293a2ae9b1882078ff016c6630219c7bd2ce60a1d561dbc4a673` |
| E-O1-078 | `o1-red2c.8ZeqZK` | `audit_identifiers.go` | `333961e4a1e2a24090cf805bb12b7307466f8c6689210b3f8edaffbc38b693ae` |
| E-O1-079 | `o1-red2c.8ZeqZK` | `engine.go` | `471f9c26449ada1686ad2c18f943832d01e9fd1e5a6c9be092d603e952f3c2f2` |
| E-O1-080 | `o1-red2c.8ZeqZK` | `engine-scaffold.diff` | `0b664b534a3bc59a00a24c00b49eeace24a414650bdc80f82f330698f5e72719` |
| E-O1-081 | `o1-red2c.8ZeqZK` | `red2c-output.log` | `c7564e5c44b2e3cd5a07158354a44ef2431be8143b415fc09ec8440f4757d5a7` |
| E-O1-082 | `o1-red2c.8ZeqZK` | `environment.txt` | `11876e18bbf89ad1960513864474fec55b7fea5667e60d19c9115067deae5e92` |
| E-O1-083 | `o1.7PryFH` | `o1_probe_test.go` | `9363f87a901c64f30bef88a7def6ed3c2e21dca79159044ef937566a3ad23dac` |
| E-O1-084 | `o1.7PryFH` | `o1-probe-output.log` | `5d3e6bb2edd9fd374d5a02bc82862b7fbc9a87c21c81ad79ba4b8cfaf92695a0` |
| E-O1-085 | `o1.7PryFH` | `environment.txt` | `665b0bb2b00e3e74fe23b6a883ca1c6ca51afb9eadc9ccacfcafb05224bd6737` |

## 5. RED-phase evidence

Historical RED-phase evidence includes expected test
failures demonstrating the original inconsistencies
and the intentionally incomplete implementation.

Successful integrity verification does not imply
that historical RED-phase tests passed.

## 6. GREEN-phase evidence

The historical GREEN evidence includes producer
verification, Engine integration, regression tests,
contractual validation, precedence tests and
identifier lifecycle verification.

The latest recorded local candidate verification
contains 28 passing permanent PROP-O1 tests.

## 7. Acceptance traceability

See [PROP-O1 acceptance matrix](PROP-O1-acceptance-matrix.md) for the mapping
of the 20 acceptance criteria to verification
references and documented limitations.

## 8. Evidence custody and limitations

Evidence paths are relative to the locally retained
evidence root. Raw evidence files are not included
in this index.

SHA-256 reverification establishes correspondence
with the retained manifests. It does not independently
establish authenticity, provenance or tamper-proof custody.

Repeated file contents across historical stages are
counted as separate evidence entries.

The shared local evidence root also contains historical
PROP-O3 evidence. Those entries are outside this index
and remain preserved separately.

## 9. Remaining integration gates

- Clean-environment candidate verification.
- Final candidate commit identification.
- Official CI verification.
- Separate Accountable Human merge authorization.
- Post-merge validation.
- Final evidence registration.

Production authorization and definitive residual
risk acceptance have not been granted.


## Final integration evidence

| Reference | Identifier |
|---|---|
| Reference baseline | `5d0de342d48914ac575287a97062dc6d120ec5d3` |
| Governance commit | `0b43adcdb801696b5221637addb34442a4df7fc3` |
| RED commit | `08482d0915b7c913f64fb1c8a65c6e75daf4da41` |
| GREEN commit | `5894932cb9444e14d7f35610761fb4eac9450934` |
| Synthetic CI merge | `d88dcbb9b2fed938a65f17534bb3f91417061560` |
| Final merge commit | `fab2e05830a2b0415fe221e5f5e02a34f1956f2a` |
| Validated Git tree | `430b41ff433305e1b029e30fd4755b43d844b83c` |

### Official evidence references

- Tracking issue:
  https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/59
- Integrated pull request:
  https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/pull/60
- Accountable Human merge authorization:
  https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/59#issuecomment-7926777312
- Official pre-merge CI:
  https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/actions/runs/50899154256
- Official post-merge CI:
  https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/actions/runs/50901162389

### Evidence boundaries

Integration completed on 2026-12-21 at 21:17:00 UTC.

The formal merge authorization records 110 verified evidence
entries across the implementation cycle.

Historical evidence manifests retain their original commit
identities and verification scope.

No production evidence, formal compliance certification or
definitive residual risk acceptance is established by this record.
