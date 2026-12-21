package referenceslice

import (
	"sync"
	"testing"
)

// DEC-IMPL-006: O1-AC-07, AC-13, AC-14, AC-15.
func TestAuditIdentifiersGovernedObjects(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	first := e.Execute(in)
	second := e.Execute(in)

	if first.Decision != PolicyAllow || first.Error != nil {
		t.Fatal("initial execution failed")
	}

	if second.Decision != PolicyDeny ||
		second.Error == nil ||
		second.Error.Code != ErrorReplayDetected {
		t.Fatal("replay protection regression")
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("unexpected connector invocation count")
	}

	if len(first.Audit) != 4 || len(second.Audit) != 1 {
		t.Fatal("unexpected audit event count")
	}

	seen := make(map[AuditEventID]bool)

	for _, out := range []FlowOutcome{first, second} {
		for _, event := range out.Audit {
			if failure := ValidateGovernedObject(&event); failure != nil {
				t.Errorf("invalid governed audit object: %v", failure)
			}

			if event.CaseID != in.Context.CaseID ||
				event.RequestID != in.Context.RequestID {
				t.Error("audit context binding mismatch")
			}

			if seen[event.AuditEventID] {
				t.Error("duplicate audit identifier")
			}

			seen[event.AuditEventID] = true
		}
	}

	if len(seen) != 5 {
		t.Errorf("distinct identifiers=%d, want 5", len(seen))
	}
}

// DEC-IMPL-006: O1-AC-20.
func TestAuditIdentifiersMalformedContext(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*FlowInput)
	}{
		{
			"empty_case",
			func(in *FlowInput) {
				in.Context.CaseID = ""
			},
		},
		{
			"invalid_case",
			func(in *FlowInput) {
				in.Context.CaseID = "case_invalid"
			},
		},
		{
			"empty_request",
			func(in *FlowInput) {
				in.Context.RequestID = ""
			},
		},
		{
			"invalid_request",
			func(in *FlowInput) {
				in.Context.RequestID = "req_invalid"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := engine()
			in, mock := validFlow()

			tt.mutate(&in)

			out := e.Execute(in)

			if out.Decision != PolicyDeny ||
				out.Error == nil ||
				out.Error.Code != ErrorValidation {
				t.Fatal("malformed context was not rejected")
			}

			if mock.InvocationCount() != 0 {
				t.Fatal("connector invoked with malformed context")
			}

			if out.Policy != nil ||
				out.Result != nil ||
				out.Evidence != nil {
				t.Fatal("authorization material released")
			}

			for _, event := range out.Audit {
				if failure := ValidateGovernedObject(&event); failure != nil {
					t.Errorf("invalid governed rejection audit: %v", failure)
				}
			}

			if len(out.Audit) != 0 {
				t.Errorf(
					"non-attributable context emitted %d audit events, want 0",
					len(out.Audit),
				)
			}

			if _, reserved := e.Store.State(
				in.Context.CaseID,
				in.Context.RequestID,
			); reserved {
				t.Error("malformed context created a replay record")
			}

			t.Logf("emitted audit events=%d", len(out.Audit))
		})
	}
}

// DEC-IMPL-006: O1-AC-04, AC-05, AC-16.
func TestAuditIdentifiersRegistryConcurrentCollision(t *testing.T) {
	const workers = 64

	registry := &memoryAuditIDRegistry{}
	id := o1ID(900)

	type reservationResult struct {
		ok  bool
		err error
	}

	results := make(chan reservationResult, workers)
	start := make(chan struct{})

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-start

			ok, err := registry.Reserve(id)

			results <- reservationResult{ok: ok, err: err}
		}()
	}

	close(start)
	wg.Wait()
	close(results)

	accepted, collisions := 0, 0

	for result := range results {
		if result.err != nil {
			t.Fatalf("unexpected registry failure: %v", result.err)
		}

		if result.ok {
			accepted++
		} else {
			collisions++
		}
	}

	if accepted != 1 || collisions != workers-1 {
		t.Errorf("accepted=%d collisions=%d, want 1/63",
			accepted, collisions)
	}

	t.Logf("accepted=%d collisions=%d", accepted, collisions)
}

// DEC-IMPL-006: preserve existing post-invocation behavior.
// PROP-O2 remains outside the authorized scope.
func TestAuditIdentifiersPostInvocationFailure(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	mock.Result.ObjectType = ObjectTypePolicyDecision

	out := e.Execute(in)

	if out.Decision != PolicyDeny ||
		out.Error == nil ||
		out.Error.Code != ErrorMalformedConnectorResult {
		t.Fatal("malformed connector result not rejected")
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("unexpected connector invocation count")
	}

	if out.Policy != nil ||
		out.Result != nil ||
		out.Evidence != nil {
		t.Fatal("authorization material released")
	}

	if state := replayState(t, e, in); state != ReplayResultRejected {
		t.Fatalf("unexpected replay state: %s", state)
	}

	if len(out.Audit) != 1 {
		t.Fatal("expected one rejection event")
	}

	event := out.Audit[0]

	if failure := ValidateGovernedObject(&event); failure != nil {
		t.Errorf("invalid governed audit event: %v", failure)
	}

	if event.EventType != AuditConnectorResultRejected {
		t.Error("unexpected audit event vocabulary")
	}

	if event.CaseID != in.Context.CaseID ||
		event.RequestID != in.Context.RequestID {
		t.Error("audit context binding mismatch")
	}
}
