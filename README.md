# Officer-Bound Digital Investigation Agent (OBDIA)

[![Bounded reference slice](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/actions/workflows/bounded-reference-slice.yml/badge.svg?branch=main)](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/actions/workflows/bounded-reference-slice.yml)
![Go](https://img.shields.io/badge/Go-1.26.5-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-Apache--2.0-blue.svg)
![Status](https://img.shields.io/badge/status-bounded%20synthetic%20reference%20slice-555)

An independent cybersecurity research and engineering project exploring a **human-accountable architecture for officer-bound AI agents supporting authorized digital investigations**.

<p align="center">
  <img
    src="docs/assets/obdia-security-architecture-hero.png"
    alt="OBDIA security architecture: Human Authority to Default Deny or Allow, AI Execution, and Tamper-Evident Evidence"
    width="100%"
  />
</p>

> **Current status:** a tested, bounded, synthetic reference slice is implemented and merged. It is a non-production security reference implementation, not an operational law-enforcement system, not a production-ready investigative platform, and not an AI system with independent legal authority.

## Why OBDIA exists

AI agents can call tools, process untrusted content and act across complex environments. In an investigative context, that creates a critical security question: **how do you ensure that technical capability never becomes independent authority?**

OBDIA explores one answer: bind every permitted action to an accountable human officer, an authorized case, a declared scope, a validity interval and an allowlisted connector capability — then fail closed whenever any required condition is missing, mismatched, stale, revoked, malformed or indeterminate.

The governing invariant is:

```text
NO TOOL OR CONNECTOR EXECUTION BEFORE A VALID POSITIVE AUTHORIZATION DECISION
```

## Reference-slice architecture

```mermaid
flowchart LR
    O["Synthetic Officer Identity"] --> C["Synthetic Case Context"]
    C --> G["Authorization Grant"]
    G --> D["Scoped Delegation"]
    D --> V["Strict Input + Schema + Semantic Validation"]
    V --> R["Global Request Reservation"]
    R --> P["Case-Scoped Replay Control"]
    P --> A{"Deterministic Authorization"}
    A -->|DENY / ERROR / INDETERMINATE| X["Fail Closed + Audit"]
    A -->|Exact ALLOW| M["Allowlisted Local Mock Connector"]
    M --> E["Evidence Envelope"]
    E --> U["Audit + Provenance + Integrity Verification"]
```

The slice is intentionally local, isolated, synthetic-data-only and mock-only. Live investigative infrastructure, real case data, production credentials and autonomous legal authority are outside this release scope.

## What is implemented

The current bounded implementation includes:

- strict raw-byte, UTF-8, duplicate-key and JSON grammar validation;
- governed schema and semantic validation for the retained data contracts;
- deterministic canonicalization and domain-separated SHA-256 integrity material;
- global request-ID reservation and case-scoped replay controls;
- deterministic injected time and authorization evaluation;
- officer, case, scope, delegation and connector-capability binding;
- default-deny behavior with `ERROR`/`INDETERMINATE` mapped to denial;
- an allowlisted **local mock connector** that is unreachable before exact `ALLOW`;
- connector-result validation;
- evidence, audit and provenance records;
- rollback/containment behavior for the bounded slice;
- an offline verifier under `cmd/verify`;
- CI, fuzzing, vulnerability analysis, static security analysis, secret scanning and SBOM generation.

## Verification evidence

The retained bounded evidence records:

| Control | Result |
|---|---|
| Go toolchain | `go1.26.5` |
| Formatting | PASS |
| `go vet` | PASS |
| `go test` | PASS |
| Acceptance criteria | AC01–AC20 PASS |
| Bounded fuzzing | PASS |
| govulncheck | 0 called findings |
| gosec | 0 unsuppressed findings; bounded suppressions documented |
| TruffleHog | 0 verified / 0 unverified secrets |
| SBOM | CycloneDX 1.6 |
| Third-party runtime dependencies | 0 |
| Third-party test dependencies | 0 |
| GitHub Actions CI | PASS on the validated implementation tree |

Canonical evidence is retained in [`docs/evidence/reference-slice/evidence-manifest.json`](docs/evidence/reference-slice/evidence-manifest.json). The table describes the evidence subject commit `72bf0dbe` recorded in that manifest. Later commits are validated by the `bounded-reference-slice` workflow on each push and pull request; that retained evidence is not regenerated retroactively.

| Evidence record | Subject commit | Source |
|---|---|---|
| [`evidence-manifest.json`](docs/evidence/reference-slice/evidence-manifest.json) | `72bf0dbe` (v0.1.0 validation) | retained manifest, historical |
| [`ci-run-evidence-578b4a12ef4a.json`](docs/evidence/reference-slice/ci-run-evidence-578b4a12ef4a.json) | `578b4a12` (DEC-IMPL-003 merge) | derived from CI run 46092824500 job log; runner files not retained |

The supplemental Codex Security Deep Security Scan is **not** represented as PASS or no-findings evidence: its final attempt did not complete because of an external usage-limit condition and produced no canonical `report.md`.

## 60-second local verification

Prerequisite: **Go 1.26.5**.

```bash
git clone https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent.git
cd officer-bound-digital-investigation-agent
go run ./cmd/verify all
```

`cmd/verify` uses the Go toolchain from one absolute `GOROOT` and runs formatting verification, `go vet` and the deterministic test suite with module/network resolution disabled for the verification phase. Any `gofmt -d` output counts as a formatting failure ([`DEC-IMPL-004`](docs/governance/decisions/DEC-IMPL-004-verifier-formatting-check-correction-and-tests.md)). `cmd/verify` does not verify the retained evidence files.

For the complete CI security-control path, see [`.github/workflows/bounded-reference-slice.yml`](.github/workflows/bounded-reference-slice.yml).

## Repository map

- [`adr/`](adr/) — architecture decision records for the bounded slice.
- [`internal/referenceslice/`](internal/referenceslice/) — Go implementation and tests.
- [`schemas/reference-slice/`](schemas/reference-slice/) — governed security-data contract schema.
- [`testdata/`](testdata/) — retained canonical vectors and synthetic fixture governance artifacts.
- [`cmd/verify/`](cmd/verify/) — one-command local verification interface.
- [`docs/governance/`](docs/governance/) — accountable-human decisions, entry gates and retained governance records.
- [`docs/architecture/`](docs/architecture/) — threat-model and architecture review material.
- [`docs/evidence/reference-slice/`](docs/evidence/reference-slice/) — bounded technical evidence and SBOM.
- [`docs/knowledge/`](docs/knowledge/) — project governance, trust, research, implementation and publication policies.

## Security and trust boundaries

OBDIA is designed around **human accountability**, not agent autonomy. The bounded reference slice does not authorize or claim:

- real-person investigation;
- real case processing;
- production credentials or secrets;
- live law-enforcement connectors;
- live Dark Web/Tor investigation;
- uncontrolled scraping or external investigative APIs;
- real wallets, private keys or blockchain transactions;
- production deployment;
- independent AI legal or investigative authority.

See [`SECURITY.md`](SECURITY.md) for vulnerability reporting and the project's defensive security scope.

## Governance and reviewability

The repository intentionally separates:

1. architecture acceptance;
2. technology/toolchain selection;
3. implementation authorization;
4. implementation evidence;
5. security/privacy review;
6. risk disposition;
7. release/publication claims.

This separation is deliberate: **documentation, model output or connector output cannot create human authority.**

Start with:

- [`adr/ADR-0001-synthetic-officer-bound-reference-slice.md`](adr/ADR-0001-synthetic-officer-bound-reference-slice.md)
- [`docs/governance/decisions/`](docs/governance/decisions/)
- [`docs/architecture/reference-slice/SYNTHETIC_OFFICER_BOUND_REFERENCE_SLICE_THREAT_MODEL_APPLICABILITY_REVIEW.md`](docs/architecture/reference-slice/SYNTHETIC_OFFICER_BOUND_REFERENCE_SLICE_THREAT_MODEL_APPLICABILITY_REVIEW.md)
- [`docs/evidence/reference-slice/evidence-manifest.json`](docs/evidence/reference-slice/evidence-manifest.json)

## Security findings and governance status

The findings recorded in DEC-IMPL-003 and the subsequent
implementation review remain part of the project's
historical security record.

Their current dispositions are tracked through separate
Accountable Human decisions.

| Finding | Governance disposition | Implementation status |
|---|---|---|
| X1 — Single-instant time evaluation | DEC-IMPL-004 | Integrated |
| O3.1 — Replay state transition enforcement | DEC-IMPL-005 R2 | Integrated |
| O1 — Distinct audit event identifiers | DEC-IMPL-006, Alternative B2 | Integrated — PR #60 |
| O2 — Outcome after connector invocation | DEC-IMPL-007, Alternative A2 | Integrated — PR #63 |
| F1 — Connector-reported failure, phase 1 | DEC-IMPL-010, Option D | Candidate implementation; integration pending |
| F2 — Evidence cites the evaluated authorization | DEC-IMPL-009, Option A | Integrated — PR #67 |
| O3.2 — Append-only replay lifecycle | PROP-O3 | Pending |
| O4 — Domain-separated result and provenance digests | DEC-IMPL-008, Alternative A | Integrated — PR #68 |

### PROP-O1 integrated implementation

The integrated implementation introduces:

- Producer-controlled audit identifier generation using
  cryptographically secure 128-bit random values.
- Atomic identifier reservation within a shared
  in-memory uniqueness domain.
- Explicit collision handling and bounded retries.
- Reservation of required identifiers before connector invocation.
- Fail-closed handling of identifier generation and reservation failures.
- Validation of rejection audit objects before emission.
- Preservation of existing caller identifier validation.

Local synthetic verification recorded 28 passing permanent
PROP-O1 tests, successful regression checks and successful
race detection.

Alternative B2 was integrated into main through PR #60
on 2026-12-21 at 21:17:00 UTC.

Official pre-merge CI (50899154256) and post-merge CI
(50901162389) completed successfully.
These results remain restricted to the bounded synthetic
reference slice and do not establish production readiness.

### Audit identifier limitations

- Absolute uniqueness across independent processes is not established.
- In-memory reservations do not survive process restarts.
- Registry memory consumption grows as identifiers are reserved.
- Reserved but unused identifiers remain unavailable for reuse.
- Non-attributable rejection contexts may produce no structured audit.
- Initial audit failures may mask other simultaneous rejection codes.
- Independently generated identifiers may coincide with valid caller IDs.
- Returned audit objects are not guaranteed to be tamper-proof
  after delivery.

See [DEC-IMPL-006](docs/governance/decisions/DEC-IMPL-006-distinct-audit-event-identifiers.md)
and [Issue #59](https://github.com/a-bonfim-tech/officer-bound-digital-investigation-agent/issues/59).

Production deployment, definitive residual risk acceptance
and merge authorization remain separate governance decisions.

## Responsible use

This project is intended for cybersecurity research, defensive architecture, AI-security engineering and controlled proof-of-concept work. It must not be represented as an official police system, an independently certified security product, a production investigative platform or evidence of institutional endorsement.

## License

Licensed under the [Apache License 2.0](LICENSE). See [`NOTICE`](NOTICE) for project attribution.
