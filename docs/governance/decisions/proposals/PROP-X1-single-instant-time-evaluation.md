# PROP-X1 — Single-Instant Time Evaluation

| Field | Value |
|---|---|
| Status | `Proposed — not effective` |
| Date | 2026-11-28 |
| Finding | X1 (OBDIA completion report, 2026-11-28) |
| Decision owner | André Luiz Vieira Bonfim (Accountable Human) |

## Finding

`Execute` reads the injected clock twice. The first reading, truncated to milliseconds, is `now`: it must equal `evaluated_at` and stamps the policy decision, evidence and audit events. The second reading, at full precision, decides grant and delegation validity.

## Affected contract clauses

- `clock_source=INJECTED_DETERMINISTIC_TIME_AUTHORITY`, `clock_skew=0` (lines 101–102).
- `VALIDITY_RULE=not_before <= evaluated_at < expires_at` (line 103).
- `DECISION_VALIDITY_RULE=evaluated_at <= decision_valid_until <= expires_at` (line 104).
- `TIMESTAMP=UTC_RFC3339_FIXED_MILLISECONDS` (line 105).

The contract evaluates validity at `evaluated_at`, not at a later reading.

## Observed behaviour

Probe test in a disposable copy (Go 1.24.7, not validation evidence), with an injected clock that returns two different readings:

| Case | `evaluated_at` | `expires_at` | Contract | Engine |
|---|---|---|---|---|
| Clock steps back across expiry | 11:00:00.000 | 11:00:00.000 | invalid | **ALLOW**, 1 connector call |
| Clock advances across expiry | 10:59:59.999 | 11:00:00.000 | valid | **DENY** `EXPIRED_AUTHORIZATION` |
| Sub-millisecond reading 10:59:59.9995 | 10:59:59.999 | 11:00:00.000 | valid | ALLOW (consistent) |

With `FixedClock`, the only clock shipped, both readings are equal and no divergence occurs. Audit and evidence timestamps always use the first reading and are consistent with each other.

## Implementation and tests

- `engine.go`: `now := canonicalTime(e.Clock.Now())` and `n := e.Clock.Now().UTC()`; validity uses `n`.
- `TestAC17bStaleContext` covers `evaluated_at ≠ now`. No test uses a non-constant clock.

## Proposed deterministic model

1. One clock reading per execution.
2. Canonicalize it to the fixed-millisecond UTC timestamp (truncation, as today).
3. Require `evaluated_at` to equal it (as today).
4. Evaluate every validity rule against that canonical instant, by parsing the canonical string.
5. Use the same instant for `PolicyDecision.evaluated_at`, `EvidenceEnvelope.created_at` and every `AuditEvent.occurred_at`.

## Alternatives

| Option | Description | Compatibility |
|---|---|---|
| A | The model above. | No interface or schema change; behaviour changes only for non-constant clocks. |
| B | Keep two readings and require clocks to be monotonic. | Still diverges for a forward-moving clock (case 2). |
| C | Keep as is and document. | Leaves case 1, an ALLOW the contract forbids. |

**Recommendation:** A. It applies the contract's own rule; it is presented as a proposal because the task forbids changing temporal behaviour without authorization.

## Acceptance criteria

1. The engine reads the clock exactly once per execution.
2. Validity decisions equal the contract rules applied to `evaluated_at`, for any injected clock.
3. All timestamps of one execution are equal.

## Required regression tests

- The three probe cases above, with expected results from the contract (cases 1 and 2 fail today).
- A clock-read counter asserting one reading per execution.
- Equality of decision, evidence and audit timestamps.
