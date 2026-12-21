package referenceslice

import (
	"reflect"
	"testing"
)

func TestReplayFaultInjectionPrecedence(t *testing.T) {
	tests := []struct {
		name       string
		from       ReplayState
		missing    bool
		otherCase  bool
		available  bool
		persistent bool
		point      bool
		wantCode   ErrorCode
		wantAvail  bool
	}{
		{name: "denied", from: ReplayDenied, available: true, persistent: true, wantCode: ErrorInternalInvariantFailure, wantAvail: true},
		{name: "invoked", from: ReplayConnectorInvoked, available: true, persistent: true, wantCode: ErrorInternalInvariantFailure, wantAvail: true},
		{name: "completed", from: ReplayCompleted, available: true, persistent: true, wantCode: ErrorInternalInvariantFailure, wantAvail: true},
		{name: "result_rejected", from: ReplayResultRejected, available: true, persistent: true, wantCode: ErrorInternalInvariantFailure, wantAvail: true},
		{name: "indeterminate", from: ReplayIndeterminateOutcome, available: true, persistent: true, wantCode: ErrorInternalInvariantFailure, wantAvail: true},
		{name: "missing", from: ReplayReserved, missing: true, available: true, persistent: true, wantCode: ErrorStorageFailure, wantAvail: true},
		{name: "other_case", from: ReplayReserved, otherCase: true, available: true, persistent: true, wantCode: ErrorStorageFailure, wantAvail: true},
		{name: "persistent", from: ReplayReserved, available: true, persistent: true, wantCode: ErrorStorageFailure},
		{name: "point", from: ReplayReserved, available: true, point: true, wantCode: ErrorStorageFailure, wantAvail: true},
		{name: "both", from: ReplayReserved, available: true, persistent: true, point: true, wantCode: ErrorStorageFailure},
		{name: "unavailable", from: ReplayReserved, persistent: true, wantCode: ErrorStorageFailure},
		{name: "unavailable_terminal", from: ReplayDenied, wantCode: ErrorStorageFailure},
		{name: "point_prohibited", from: ReplayDenied, available: true, point: true, wantCode: ErrorInternalInvariantFailure, wantAvail: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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
			if tt.from != ReplayReserved {
				if tt.from != ReplayDenied {
					step(ReplayConnectorInvoked)
				}
				if tt.from != ReplayConnectorInvoked {
					step(tt.from)
				}
			}
			before := e.Store.replay[c][r]
			reservation := e.Store.global[r]
			targetCase, targetRequest := c, r
			if tt.missing {
				targetRequest = RequestID("req_000000000000000000000000000000ff")
			}
			if tt.otherCase {
				targetCase = CaseID("case_000000000000000000000000000000ff")
			}
			e.Store.Available = tt.available
			e.Store.failStoreOnConnectorTransition = tt.persistent
			e.Store.failConnectorTransition = tt.point
			f := e.Store.Transition(targetCase, targetRequest, ReplayConnectorInvoked)
			if f == nil || f.Code != tt.wantCode {
				t.Errorf("error = %v, want %s", f, tt.wantCode)
			}
			if e.Store.Available != tt.wantAvail {
				t.Errorf("available = %t, want %t", e.Store.Available, tt.wantAvail)
			}
			if !reflect.DeepEqual(e.Store.replay[c][r], before) || !reflect.DeepEqual(e.Store.global[r], reservation) {
				t.Error("original records changed")
			}
			if tt.missing || tt.otherCase {
				if _, ok := e.Store.State(targetCase, targetRequest); ok {
					t.Error("unexpected replay record created")
				}
			}
			if mock.InvocationCount() != 0 {
				t.Error("unexpected connector invocation")
			}
		})
	}
}
