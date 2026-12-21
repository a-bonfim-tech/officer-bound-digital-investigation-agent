package referenceslice

import (
	"errors"
	"testing"
	"time"
)

func o1InitialAuditFailureProducer(
	registryFailure bool,
) (*AuditIDProducer, *o1Generator, *o1Registry) {
	g := &o1Generator{
		err: errors.New("synthetic generator failure"),
	}

	r := &o1Registry{
		used: make(map[AuditEventID]bool),
	}

	if registryFailure {
		g.ids = []AuditEventID{o1ID(901)}
		r.failAt = 1
	}

	return &AuditIDProducer{
		generator: g,
		registry:  r,
	}, g, r
}

func o1AssertInitialAuditFailure(
	t *testing.T,
	out FlowOutcome,
	mock *LocalMock,
) {
	t.Helper()

	if out.Decision != PolicyDeny {
		t.Fatalf("decision=%s, want DENY", out.Decision)
	}

	if out.Error == nil ||
		out.Error.Code != ErrorInternalInvariantFailure {
		t.Fatalf("unexpected error: %v", out.Error)
	}

	if mock.InvocationCount() != 0 {
		t.Fatal("connector invoked after initial audit failure")
	}

	if out.Policy != nil ||
		out.Result != nil ||
		out.Evidence != nil {
		t.Fatal("authorization material released")
	}

	if len(out.Audit) != 0 {
		t.Fatal("audit emitted without reserved identifier")
	}
}

func o1AssertInitialFailureCalls(
	t *testing.T,
	g *o1Generator,
	r *o1Registry,
	registryFailure bool,
) {
	t.Helper()

	wantRegistryCalls := 0

	if registryFailure {
		wantRegistryCalls = 1
	}

	if g.calls != 1 || r.calls != wantRegistryCalls {
		t.Fatalf(
			"generator calls=%d registry calls=%d, want 1/%d",
			g.calls,
			r.calls,
			wantRegistryCalls,
		)
	}

	if len(r.used) != 0 {
		t.Fatal("unexpected identifier reservation")
	}
}

// DEC-IMPL-006 / O1-OBS-01.
func o1TestSimultaneousAuditFailures(
	t *testing.T,
	registryFailure bool,
) {
	t.Helper()

	tests := []struct {
		name   string
		mutate func(*Engine, *FlowInput)
		code   ErrorCode
	}{
		{
			"missing_store",
			func(e *Engine, in *FlowInput) {
				e.Store = nil
			},
			ErrorStorageFailure,
		},
		{
			"missing_grant",
			func(e *Engine, in *FlowInput) {
				in.Grant = nil
			},
			ErrorAuthorizationDenied,
		},
		{
			"stale_context",
			func(e *Engine, in *FlowInput) {
				in.Context.EvaluatedAt =
					ts("2026-08-12T09:59:59.999Z")
			},
			ErrorStaleDecision,
		},
		{
			"invalid_caller_id",
			func(e *Engine, in *FlowInput) {
				in.AuditEventID = "evt_invalid"
			},
			ErrorValidation,
		},
		{
			"revoked_grant",
			func(e *Engine, in *FlowInput) {
				in.Grant.State = GrantRevoked
			},
			ErrorRevokedAuthorization,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baselineEngine := engine()
			baselineInput, baselineMock := validFlow()

			tt.mutate(baselineEngine, &baselineInput)

			baseline := baselineEngine.Execute(baselineInput)

			if baseline.Decision != PolicyDeny ||
				baseline.Error == nil ||
				baseline.Error.Code != tt.code ||
				baselineMock.InvocationCount() != 0 {
				t.Fatalf("unexpected baseline: %v", baseline.Error)
			}

			e := engine()
			in, mock := validFlow()

			tt.mutate(e, &in)

			producer, g, r :=
				o1InitialAuditFailureProducer(registryFailure)

			e.auditIDs = producer

			out := e.Execute(in)

			o1AssertInitialAuditFailure(t, out, mock)
			o1AssertInitialFailureCalls(t, g, r, registryFailure)

			if e.Store != nil {
				if _, exists := e.Store.State(
					in.Context.CaseID,
					in.Context.RequestID,
				); exists {
					t.Fatal("unexpected replay record")
				}
			}

			t.Logf(
				"baseline=%s simultaneous=%s connector_calls=%d audit_events=%d",
				baseline.Error.Code,
				out.Error.Code,
				mock.InvocationCount(),
				len(out.Audit),
			)
		})
	}
}

func TestAuditIdentifiersSimultaneousGeneratorFailures(t *testing.T) {
	o1TestSimultaneousAuditFailures(t, false)
}

func TestAuditIdentifiersSimultaneousRegistryFailures(t *testing.T) {
	o1TestSimultaneousAuditFailures(t, true)
}

// DEC-IMPL-003 and DEC-IMPL-006 / O1-OBS-01.
func TestAuditIdentifiersReplayOwnershipDuringAuditFailure(t *testing.T) {
	for _, tt := range []struct {
		name            string
		registryFailure bool
	}{
		{"generator_failure", false},
		{"registry_failure", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := engine()
			in, mock := validFlow()

			reserveInFlight(t, e, in)

			producer, g, r :=
				o1InitialAuditFailureProducer(tt.registryFailure)

			e.auditIDs = producer

			out := e.Execute(in)

			o1AssertInitialAuditFailure(t, out, mock)
			o1AssertInitialFailureCalls(
				t, g, r, tt.registryFailure,
			)

			if state := replayState(t, e, in); state != ReplayReserved {
				t.Fatalf("original replay state modified: %s", state)
			}

			t.Logf("original replay state preserved: %s",
				replayState(t, e, in))
		})
	}
}

// DEC-IMPL-004 and DEC-IMPL-006 / O1-OBS-01.
func TestAuditIdentifiersSingleInstantDuringAuditFailure(t *testing.T) {
	for _, tt := range []struct {
		name            string
		registryFailure bool
	}{
		{"generator_failure", false},
		{"registry_failure", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			now, err := time.Parse(
				timestampLayout,
				"2026-08-12T10:00:00.000Z",
			)

			if err != nil {
				t.Fatal(err)
			}

			clock := &sequenceClock{
				first:  now,
				second: now.Add(time.Hour),
			}

			producer, g, r :=
				o1InitialAuditFailureProducer(tt.registryFailure)

			e := &Engine{
				Clock:    clock,
				Store:    NewReservationStore(),
				auditIDs: producer,
			}

			in, mock := validFlow()

			out := e.Execute(in)

			o1AssertInitialAuditFailure(t, out, mock)
			o1AssertInitialFailureCalls(
				t, g, r, tt.registryFailure,
			)

			if clock.calls != 1 {
				t.Fatalf("clock reads=%d, want 1", clock.calls)
			}

			if _, exists := e.Store.State(
				in.Context.CaseID,
				in.Context.RequestID,
			); exists {
				t.Fatal("unexpected replay record")
			}

			t.Logf("clock reads=%d", clock.calls)
		})
	}
}
