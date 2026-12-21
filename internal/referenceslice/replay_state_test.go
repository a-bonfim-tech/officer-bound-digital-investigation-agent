package referenceslice

import (
	"sync"
	"testing"
	"time"
)

// Regression tests for DEC-IMPL-003: replay-record ownership, fail-closed
// replay transitions and pre-invocation identifier binding.

func reserveInFlight(t *testing.T, e *Engine, in FlowInput) {
	t.Helper()
	digest, _, f := IntegrityDigest(&in.Context, ObjectTypeAuthorizationContext)
	if f != nil {
		t.Fatal(f)
	}
	if f := e.Store.Reserve(in.Context.RequestID, in.Context.CaseID, digest, in.Context.EvaluatedAt); f != nil {
		t.Fatal(f)
	}
}

func replayState(t *testing.T, e *Engine, in FlowInput) ReplayState {
	t.Helper()
	state, ok := e.Store.State(in.Context.CaseID, in.Context.RequestID)
	if !ok {
		t.Fatal("replay record absent")
	}
	return state
}

func TestReplayOfReservedRequestDoesNotMutateOriginalRecord(t *testing.T) {
	e := engine()
	in, mock := validFlow()
	reserveInFlight(t, e, in)
	out := e.Execute(in)
	if out.Error == nil || out.Error.Code != ErrorReplayDetected || mock.InvocationCount() != 0 {
		t.Fatalf("replay not denied: %+v calls=%d", out.Error, mock.InvocationCount())
	}
	if state := replayState(t, e, in); state != ReplayReserved {
		t.Fatalf("replay attempt rewrote the original record to %s", state)
	}
}

func TestPreReservationFailureDoesNotMutateExistingRecord(t *testing.T) {
	e := engine()
	in, _ := validFlow()
	reserveInFlight(t, e, in)
	stale := in
	stale.Context.EvaluatedAt = ts("2026-08-12T09:59:59.999Z")
	if out := e.Execute(stale); out.Error == nil || out.Error.Code != ErrorStaleDecision {
		t.Fatalf("stale context not denied: %+v", out.Error)
	}
	if state := replayState(t, e, in); state != ReplayReserved {
		t.Fatalf("denied execution rewrote another execution's record to %s", state)
	}
}

// replayingConnector submits the same request again while the original call is in flight.
type replayingConnector struct {
	inner  *LocalMock
	engine *Engine
	input  FlowInput
	replay FlowOutcome
}

func (r *replayingConnector) Invoke(req ConnectorRequest) ConnectorResult {
	r.replay = r.engine.Execute(r.input)
	return r.inner.Invoke(req)
}

func TestReplayDuringConnectorCallLeavesOriginalCompleted(t *testing.T) {
	e := engine()
	in, mock := validFlow()
	rc := &replayingConnector{inner: mock, engine: e}
	in.Connector = rc
	rc.input = in
	out := e.Execute(in)
	if out.Decision != PolicyAllow || out.Evidence == nil {
		t.Fatalf("original denied: %+v", out.Error)
	}
	if rc.replay.Error == nil || rc.replay.Error.Code != ErrorReplayDetected || rc.replay.Evidence != nil {
		t.Fatalf("in-flight replay not denied: %+v", rc.replay.Error)
	}
	if mock.InvocationCount() != 1 {
		t.Fatalf("connector calls=%d, want 1", mock.InvocationCount())
	}
	if state := replayState(t, e, in); state != ReplayCompleted {
		t.Fatalf("original record is %s, want COMPLETED", state)
	}
}

func TestConnectorInvokedTransitionFailureFailsClosed(t *testing.T) {
	now, _ := time.Parse(timestampLayout, "2026-08-12T10:00:00.000Z")
	store := NewReservationStore()
	store.failConnectorTransition = true
	clock := &sequenceClock{first: now, second: now}
	e := &Engine{Clock: clock, Store: store}
	in, mock := validFlow()
	out := e.Execute(in)
	if out.Decision != PolicyDeny || out.Error == nil || out.Error.Code != ErrorStorageFailure || out.Evidence != nil || out.Policy != nil {
		t.Fatalf("store failure before invocation did not fail closed: %+v", out)
	}
	if mock.InvocationCount() != 0 {
		t.Fatalf("connector invoked after failed CONNECTOR_INVOKED transition: calls=%d", mock.InvocationCount())
	}
	if clock.calls != 1 {
		t.Fatalf("clock reads=%d, want 1", clock.calls)
	}
	if out.Result != nil {
		t.Fatal("result released after failed transition")
	}
	if state := replayState(t, e, in); state != ReplayDenied {
		t.Fatalf("replay state=%s, want DENIED", state)
	}
}

// storeBreakingConnector makes the replay store unavailable during the call.
type storeBreakingConnector struct {
	inner *LocalMock
	store *ReservationStore
}

func (c *storeBreakingConnector) Invoke(req ConnectorRequest) ConnectorResult {
	c.store.Available = false
	return c.inner.Invoke(req)
}

func TestCompletedTransitionFailureNeverReturnsAllow(t *testing.T) {
	e := engine()
	in, mock := validFlow()
	in.Connector = &storeBreakingConnector{inner: mock, store: e.Store}
	out := e.Execute(in)
	if out.Decision == PolicyAllow || out.Error == nil || out.Error.Code != ErrorStorageFailure {
		t.Fatalf("unrecorded completion returned %s err=%+v", out.Decision, out.Error)
	}
	if out.Evidence != nil || out.Result != nil || out.Policy != nil {
		t.Fatal("result or evidence released without a recorded COMPLETED state")
	}
	if mock.InvocationCount() != 1 {
		t.Fatalf("connector calls=%d, want 1", mock.InvocationCount())
	}
}

func TestRejectedResultIsNeverRecordedAsDenied(t *testing.T) {
	e := engine()
	in, mock := validFlow()
	mock.Result.ObjectType = ObjectTypePolicyDecision
	out := e.Execute(in)
	if out.Error == nil || out.Error.Code != ErrorMalformedConnectorResult || out.Evidence != nil {
		t.Fatalf("malformed result accepted: %+v", out.Error)
	}
	if state := replayState(t, e, in); state != ReplayResultRejected {
		t.Fatalf("record is %s after a connector call, want RESULT_REJECTED", state)
	}
}

func TestInvalidCallerIdentifiersRejectBeforeConnector(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*FlowInput)
	}{
		{"evidence_id", func(i *FlowInput) { i.EvidenceID = EvidenceID("evid_not-hex") }},
		{"audit_event_id", func(i *FlowInput) { i.AuditEventID = AuditEventID("evt_short") }},
		{"decision_id", func(i *FlowInput) { i.DecisionID = DecisionID("decision") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := engine()
			in, mock := validFlow()
			tt.mutate(&in)
			out := e.Execute(in)
			if out.Decision != PolicyDeny || out.Error == nil || out.Error.Code != ErrorValidation || out.Evidence != nil {
				t.Fatalf("invalid %s not rejected: %+v", tt.name, out.Error)
			}
			if mock.InvocationCount() != 0 {
				t.Fatalf("connector invoked with invalid %s", tt.name)
			}
			if _, reserved := e.Store.State(in.Context.CaseID, in.Context.RequestID); reserved {
				t.Fatalf("request reserved despite invalid %s", tt.name)
			}
		})
	}
}

func TestRequestBoundToEvaluatedDecision(t *testing.T) {
	e := engine()
	in, mock := validFlow()
	in.Request.DecisionID = DecisionID("dec_00000000000000000000000000000009")
	out := e.Execute(in)
	if out.Decision != PolicyDeny || out.Error == nil || out.Error.Code != ErrorValidation || mock.InvocationCount() != 0 {
		t.Fatalf("request for another decision executed: %+v calls=%d", out.Error, mock.InvocationCount())
	}
	if state := replayState(t, e, in); state != ReplayDenied {
		t.Fatalf("record is %s, want DENIED", state)
	}
}

func TestConcurrentSameRequestExecutesAtMostOnce(t *testing.T) {
	const workers = 32
	e := engine()
	in, mock := validFlow()
	outcomes := make([]FlowOutcome, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			outcomes[i] = e.Execute(in)
		}(i)
	}
	wg.Wait()
	allowed, replays := 0, 0
	for _, out := range outcomes {
		switch {
		case out.Decision == PolicyAllow:
			allowed++
		case out.Error != nil && out.Error.Code == ErrorReplayDetected:
			replays++
		default:
			t.Fatalf("unexpected outcome: %+v", out.Error)
		}
	}
	if allowed != 1 || replays != workers-1 || mock.InvocationCount() != 1 {
		t.Fatalf("allowed=%d replays=%d calls=%d", allowed, replays, mock.InvocationCount())
	}
	if state := replayState(t, e, in); state != ReplayCompleted {
		t.Fatalf("record is %s, want COMPLETED", state)
	}
}

func TestPersistentStorageFailureAfterReservationFailsClosed(t *testing.T) {
	now, err := time.Parse(timestampLayout, "2026-08-12T10:00:00.000Z")
	if err != nil {
		t.Fatal(err)
	}

	store := NewReservationStore()
	store.failStoreOnConnectorTransition = true

	clock := &sequenceClock{first: now, second: now}
	e := &Engine{Clock: clock, Store: store}

	in, mock := validFlow()
	out := e.Execute(in)

	if out.Decision != PolicyDeny {
		t.Fatalf("decision=%s, want DENY", out.Decision)
	}

	if out.Error == nil || out.Error.Code != ErrorStorageFailure {
		t.Fatalf("expected storage failure, got %v", out.Error)
	}

	if mock.InvocationCount() != 0 {
		t.Fatal("connector invoked despite storage failure")
	}

	if out.Policy != nil || out.Result != nil || out.Evidence != nil {
		t.Fatal("authorization material or evidence released")
	}

	if clock.calls != 1 {
		t.Fatalf("clock reads=%d, want 1", clock.calls)
	}

	if store.Available {
		t.Fatal("persistent storage failure was not injected")
	}

	if state := replayState(t, e, in); state != ReplayReserved {
		t.Fatalf("replay state=%s, want RESERVED", state)
	}
}
