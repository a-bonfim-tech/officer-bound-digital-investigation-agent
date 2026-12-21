package referenceslice

import (
	"sync"
	"testing"
	"time"
)

// DEC-IMPL-006: O1-AC-04, AC-07, AC-08.
func TestAuditIdentifiersConcurrentExecutions(t *testing.T) {
	const workers = 32

	e := engine()
	in, mock := validFlow()

	outcomes := make([]FlowOutcome, workers)

	var wg sync.WaitGroup
	start := make(chan struct{})

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()
			<-start
			outcomes[i] = e.Execute(in)
		}(i)
	}

	close(start)
	wg.Wait()

	allowed, denied, total := 0, 0, 0
	seen := make(map[AuditEventID]bool)

	for _, out := range outcomes {
		switch {
		case out.Decision == PolicyAllow:
			allowed++

			if len(out.Audit) != 4 {
				t.Error("successful flow must emit four events")
			}

		case out.Decision == PolicyDeny &&
			out.Error != nil &&
			out.Error.Code == ErrorReplayDetected:

			denied++

			if len(out.Audit) != 1 {
				t.Error("replay must emit one rejection event")
			}

			if out.Evidence != nil {
				t.Error("replay released evidence")
			}

		default:
			t.Fatalf("unexpected outcome: %+v", out.Error)
		}

		for _, event := range out.Audit {
			total++

			if failure := ValidateAuditEventID(event.AuditEventID); failure != nil {
				t.Errorf("invalid audit ID: %v", failure)
			}

			if seen[event.AuditEventID] {
				t.Errorf("duplicate audit ID: %s", event.AuditEventID)
			}

			seen[event.AuditEventID] = true
		}
	}

	if allowed != 1 || denied != workers-1 {
		t.Errorf("allowed=%d denied=%d", allowed, denied)
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("concurrent replay protection regression")
	}

	if total != workers+3 || len(seen) != total {
		t.Errorf("events=%d distinct_ids=%d, want 35/35",
			total, len(seen))
	}

	if state := replayState(t, e, in); state != ReplayCompleted {
		t.Fatalf("unexpected replay state: %s", state)
	}

	t.Logf("allowed=%d denied=%d events=%d distinct_ids=%d connector_calls=%d",
		allowed, denied, total, len(seen), mock.InvocationCount())
}

// DEC-IMPL-006: O1-AC-03, AC-04.
func TestAuditIdentifiersSharedRegistry(t *testing.T) {
	const instances = 8

	seen := make(map[AuditEventID]bool)
	total := 0

	for i := 0; i < instances; i++ {
		e := engine()
		in, mock := validFlow()

		out := e.Execute(in)

		if out.Decision != PolicyAllow ||
			out.Error != nil ||
			mock.InvocationCount() != 1 {

			t.Fatal("independent synthetic flow failed")
		}

		if len(out.Audit) != 4 {
			t.Fatal("expected four audit events")
		}

		for _, event := range out.Audit {
			total++

			if failure := ValidateAuditEventID(event.AuditEventID); failure != nil {
				t.Errorf("invalid audit ID: %v", failure)
			}

			if seen[event.AuditEventID] {
				t.Errorf("duplicate across engine instances: %s",
					event.AuditEventID)
			}

			seen[event.AuditEventID] = true
		}
	}

	if total != 32 || len(seen) != 32 {
		t.Errorf("events=%d distinct_ids=%d, want 32/32",
			total, len(seen))
	}
}

// DEC-IMPL-006: O1-AC-20.
func TestAuditIdentifiersEarlyDenials(t *testing.T) {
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
			"unavailable_store",
			func(e *Engine, in *FlowInput) {
				e.Store.Available = false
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
			"missing_delegation",
			func(e *Engine, in *FlowInput) {
				in.Delegation = nil
			},
			ErrorAuthorizationDenied,
		},
		{
			"missing_capability",
			func(e *Engine, in *FlowInput) {
				in.Capability = nil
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
	}

	seen := make(map[AuditEventID]bool)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := engine()
			in, mock := validFlow()

			in.AuditEventID = AuditEventID("evt_invalid")

			tt.mutate(e, &in)

			if tt.name == "unavailable_store" {
				in.AuditEventID = AuditEventID("evt_" + testHex)
			}

			out := e.Execute(in)

			if out.Decision != PolicyDeny ||
				out.Error == nil ||
				out.Error.Code != tt.code {

				t.Fatalf("unexpected denial: %v", out.Error)
			}

			if mock.InvocationCount() != 0 {
				t.Fatal("unexpected connector invocation")
			}

			if out.Policy != nil ||
				out.Result != nil ||
				out.Evidence != nil {

				t.Fatal("unexpected authorization material")
			}

			if len(out.Audit) != 1 {
				t.Fatal("expected one rejection event")
			}

			event := out.Audit[0]

			if failure := ValidateAuditEventID(event.AuditEventID); failure != nil {
				t.Errorf("invalid rejection ID: %v", failure)
			}

			if event.AuditEventID == in.AuditEventID {
				t.Error("caller identifier reused in rejection audit")
			}

			if seen[event.AuditEventID] {
				t.Error("duplicate early rejection identifier")
			}

			seen[event.AuditEventID] = true

			if event.CaseID != in.Context.CaseID ||
				event.RequestID != in.Context.RequestID {

				t.Error("audit context binding mismatch")
			}
		})
	}
}

// DEC-IMPL-006: O1-AC-09.
func TestAuditIdentifiersSingleInstant(t *testing.T) {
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

	e := &Engine{
		Clock: clock,
		Store: NewReservationStore(),
	}

	in, mock := validFlow()
	out := e.Execute(in)

	if out.Decision != PolicyAllow ||
		out.Error != nil ||
		mock.InvocationCount() != 1 {

		t.Fatal("valid flow failed")
	}

	if clock.calls != 1 {
		t.Errorf("clock reads=%d, want 1", clock.calls)
	}

	if len(out.Audit) != 4 {
		t.Fatal("expected four audit events")
	}

	for _, event := range out.Audit {
		if event.OccurredAt != in.Context.EvaluatedAt {
			t.Error("audit timestamp differs from canonical instant")
		}
	}
}
