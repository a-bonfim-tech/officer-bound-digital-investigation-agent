package referenceslice

import (
	"reflect"
	"testing"
)

func TestReplayTransitionMatrix(t *testing.T) {
	states := []ReplayState{
		ReplayReserved, ReplayDenied, ReplayConnectorInvoked,
		ReplayResultRejected, ReplayCompleted, ReplayIndeterminateOutcome,
	}
	targets := append(append([]ReplayState{}, states...), ReplayState("UNKNOWN"), ReplayState(""))
	allowed := map[ReplayState]map[ReplayState]bool{
		ReplayReserved:         {ReplayDenied: true, ReplayConnectorInvoked: true},
		ReplayConnectorInvoked: {ReplayResultRejected: true, ReplayCompleted: true, ReplayIndeterminateOutcome: true},
	}
	for _, from := range states {
		for _, to := range targets {
			t.Run(string(from)+"/to_"+string(to), func(t *testing.T) {
				e := engine()
				in, mock := validFlow()
				reserveInFlight(t, e, in)
				c, r := in.Context.CaseID, in.Context.RequestID
				step := func(state ReplayState) {
					t.Helper()
					if f := e.Store.Transition(c, r, state); f != nil {
						t.Fatalf("setup transition to %s: %v", state, f)
					}
				}
				if from != ReplayReserved {
					if from != ReplayDenied {
						step(ReplayConnectorInvoked)
					}
					if from != ReplayConnectorInvoked {
						step(from)
					}
				}
				before := e.Store.replay[c][r]
				reservation := e.Store.global[r]
				if before.State != from {
					t.Fatalf("setup state = %s, want %s", before.State, from)
				}
				f := e.Store.Transition(c, r, to)
				want := before
				if allowed[from][to] {
					if f != nil {
						t.Errorf("permitted transition rejected: %v", f)
					}
					want.State = to
				} else if f == nil || f.Code != ErrorInternalInvariantFailure {
					t.Errorf("prohibited transition: expected INTERNAL_INVARIANT_FAILURE, got %v", f)
				}
				if got := e.Store.replay[c][r]; !reflect.DeepEqual(got, want) {
					t.Errorf("record differs: got %+v, want %+v", got, want)
				}
				if !reflect.DeepEqual(e.Store.global[r], reservation) {
					t.Error("global reservation changed")
				}
				if mock.InvocationCount() != 0 {
					t.Error("unexpected connector invocation")
				}
			})
		}
	}
}

func TestReplayTransitionCaseIsolationAndStorageFailure(t *testing.T) {
	e := engine()
	in, mock := validFlow()
	reserveInFlight(t, e, in)
	c, r := in.Context.CaseID, in.Context.RequestID
	other := CaseID("case_000000000000000000000000000000ff")
	before := e.Store.replay[c][r]
	reservation := e.Store.global[r]
	if _, ok := e.Store.State(other, r); ok {
		t.Error("cross-case state exposed")
	}
	if f := e.Store.Transition(other, r, ReplayDenied); f == nil {
		t.Error("cross-case transition accepted")
	}
	if f := e.Store.Reserve(r, other, reservation.CanonicalInputHash, reservation.ReservedAt); f == nil || f.Code != ErrorReplayDetected {
		t.Errorf("global duplicate reservation not rejected: %v", f)
	}
	e.Store.Available = false
	if f := e.Store.Transition(c, r, ReplayDenied); f == nil || f.Code != ErrorStorageFailure {
		t.Errorf("unavailable store did not reject transition: %v", f)
	}
	if !reflect.DeepEqual(e.Store.replay[c][r], before) || !reflect.DeepEqual(e.Store.global[r], reservation) {
		t.Error("original records changed")
	}
	if mock.InvocationCount() != 0 {
		t.Error("unexpected connector invocation")
	}
}
