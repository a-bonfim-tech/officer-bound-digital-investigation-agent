package referenceslice

import "testing"

// DEC-IMPL-007: authorization decisions, external outcomes
// and recorded replay states have distinct semantics.
func TestO2OutcomeSemantics(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(*Engine, *FlowInput, *LocalMock)
		wantCalls  int
		wantState  ReplayState
		wantError  ErrorCode
		wantRecord bool
	}{
		{
			name: "missing_authorization",
			setup: func(e *Engine, in *FlowInput, m *LocalMock) {
				in.Grant = nil
			},
			wantCalls: 0,
			wantError: ErrorAuthorizationDenied,
		},
		{
			name: "revoked_authorization",
			setup: func(e *Engine, in *FlowInput, m *LocalMock) {
				in.Grant.State = GrantRevoked
			},
			wantCalls:  0,
			wantState:  ReplayDenied,
			wantError:  ErrorRevokedAuthorization,
			wantRecord: true,
		},
		{
			name: "O2_F01_rejected_result",
			setup: func(e *Engine, in *FlowInput, m *LocalMock) {
				m.Result.ObjectType = ObjectTypePolicyDecision
			},
			wantCalls:  1,
			wantState:  ReplayResultRejected,
			wantError:  ErrorMalformedConnectorResult,
			wantRecord: true,
		},
		{
			name: "O2_F02_post_invocation_storage_failure",
			setup: func(e *Engine, in *FlowInput, m *LocalMock) {
				in.Connector = &storeBreakingConnector{
					inner: m,
					store: e.Store,
				}
			},
			wantCalls:  1,
			wantState:  ReplayConnectorInvoked,
			wantError:  ErrorStorageFailure,
			wantRecord: true,
		},
		{
			name: "O2_F03_persistent_pre_invocation_failure",
			setup: func(e *Engine, in *FlowInput, m *LocalMock) {
				e.Store.failStoreOnConnectorTransition = true
			},
			wantCalls:  0,
			wantState:  ReplayReserved,
			wantError:  ErrorStorageFailure,
			wantRecord: true,
		},
		{
			name: "recoverable_pre_invocation_transition_failure",
			setup: func(e *Engine, in *FlowInput, m *LocalMock) {
				e.Store.failConnectorTransition = true
			},
			wantCalls:  0,
			wantState:  ReplayDenied,
			wantError:  ErrorStorageFailure,
			wantRecord: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := engine()
			in, mock := validFlow()

			tt.setup(e, &in, mock)

			out := e.Execute(in)

			if out.Decision != PolicyDeny {
				t.Errorf("decision=%s, want DENY", out.Decision)
			}

			if out.Error == nil || out.Error.Code != tt.wantError {
				t.Errorf("error=%v, want %s", out.Error, tt.wantError)
			}

			if out.Policy != nil || out.Result != nil || out.Evidence != nil {
				t.Error("failed execution released governed material")
			}

			if calls := mock.InvocationCount(); calls != tt.wantCalls {
				t.Errorf("calls=%d, want %d", calls, tt.wantCalls)
			}

			state, exists := e.Store.State(
				in.Context.CaseID,
				in.Context.RequestID,
			)

			if exists != tt.wantRecord {
				t.Errorf("record exists=%t, want %t", exists, tt.wantRecord)
			}

			if tt.wantRecord && state != tt.wantState {
				t.Errorf("state=%s, want %s", state, tt.wantState)
			}

			if tt.wantCalls > 0 && state == ReplayDenied {
				t.Error("post-invocation execution recorded as DENIED")
			}

			t.Logf(
				"decision=%s calls=%d state=%s exists=%t",
				out.Decision,
				mock.InvocationCount(),
				state,
				exists,
			)
		})
	}
}

// DEC-IMPL-007: O2-AC-11.
func TestO2AllowRequiresCompletedAndValidEvidence(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	out := e.Execute(in)

	if out.Decision != PolicyAllow || out.Error != nil {
		t.Fatalf("valid execution failed: %+v", out.Error)
	}

	if out.Policy == nil || out.Result == nil || out.Evidence == nil {
		t.Fatal("successful execution lacks governed material")
	}

	if out.Policy.Decision != PolicyAllow {
		t.Fatal("successful execution lacks authorization")
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("unexpected connector invocation count")
	}

	if state := replayState(t, e, in); state != ReplayCompleted {
		t.Fatalf("state=%s, want COMPLETED", state)
	}

	if failure := ValidateGovernedObject(out.Evidence); failure != nil {
		t.Fatalf("invalid evidence: %+v", failure)
	}
}

// DEC-IMPL-007: O2-AC-09 and O2-AC-10.
func TestO2ReplayAfterFailedExecution(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*Engine, *FlowInput, *LocalMock)
		wantState ReplayState
		wantCalls int
		wantError ErrorCode
	}{
		{
			name: "authorization_denied",
			setup: func(e *Engine, in *FlowInput, m *LocalMock) {
				in.Grant.State = GrantRevoked
			},
			wantState: ReplayDenied,
			wantCalls: 0,
			wantError: ErrorRevokedAuthorization,
		},
		{
			name: "result_rejected",
			setup: func(e *Engine, in *FlowInput, m *LocalMock) {
				m.Result.ObjectType = ObjectTypePolicyDecision
			},
			wantState: ReplayResultRejected,
			wantCalls: 1,
			wantError: ErrorMalformedConnectorResult,
		},
		{
			name: "post_invocation_storage_failure",
			setup: func(e *Engine, in *FlowInput, m *LocalMock) {
				in.Connector = &storeBreakingConnector{
					inner: m,
					store: e.Store,
				}
			},
			wantState: ReplayConnectorInvoked,
			wantCalls: 1,
			wantError: ErrorStorageFailure,
		},
		{
			name: "pre_invocation_storage_failure",
			setup: func(e *Engine, in *FlowInput, m *LocalMock) {
				e.Store.failStoreOnConnectorTransition = true
			},
			wantState: ReplayReserved,
			wantCalls: 0,
			wantError: ErrorStorageFailure,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := engine()
			in, mock := validFlow()

			tt.setup(e, &in, mock)

			first := e.Execute(in)

			if first.Decision != PolicyDeny ||
				first.Error == nil ||
				first.Error.Code != tt.wantError {
				t.Fatalf("unexpected initial outcome: %+v", first)
			}

			if first.Policy != nil ||
				first.Result != nil ||
				first.Evidence != nil {
				t.Fatal("initial failure released governed material")
			}

			if mock.InvocationCount() != tt.wantCalls {
				t.Fatal("unexpected initial invocation count")
			}

			if state := replayState(t, e, in); state != tt.wantState {
				t.Fatalf("initial state=%s, want %s", state, tt.wantState)
			}

			// Restore synthetic store availability without
			// deleting or rewriting the original reservation.
			e.Store.Available = true
			e.Store.failConnectorTransition = false
			e.Store.failStoreOnConnectorTransition = false

			retry, retryMock := validFlow()

			for attempt := 0; attempt < 2; attempt++ {
				out := e.Execute(retry)

				if out.Decision != PolicyDeny ||
					out.Error == nil ||
					out.Error.Code != ErrorReplayDetected {
					t.Fatalf("replay not rejected: %+v", out)
				}

				if out.Policy != nil ||
					out.Result != nil ||
					out.Evidence != nil {
					t.Fatal("replay released governed material")
				}

				if retryMock.InvocationCount() != 0 {
					t.Fatal("replay invoked connector")
				}

				if mock.InvocationCount() != tt.wantCalls {
					t.Fatal("original invocation count changed")
				}

				if state := replayState(t, e, in); state != tt.wantState {
					t.Fatalf("replay changed original state to %s", state)
				}
			}

			t.Logf(
				"original_calls=%d replay_calls=%d preserved_state=%s",
				mock.InvocationCount(),
				retryMock.InvocationCount(),
				replayState(t, e, in),
			)
		})
	}
}

// DEC-IMPL-007: component-level evidence validation.
// This test does not exercise the engine's post-invocation
// evidence rejection branch.
func TestO2InvalidEvidenceValidation(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	out := e.Execute(in)

	if out.Decision != PolicyAllow ||
		out.Error != nil ||
		out.Evidence == nil ||
		mock.InvocationCount() != 1 {
		t.Fatal("valid evidence fixture unavailable")
	}

	tests := []struct {
		name   string
		mutate func(*EvidenceEnvelope)
	}{
		{
			name: "invalid_object_type",
			mutate: func(ev *EvidenceEnvelope) {
				ev.ObjectType = ObjectTypePolicyDecision
			},
		},
		{
			name: "invalid_evidence_identifier",
			mutate: func(ev *EvidenceEnvelope) {
				ev.EvidenceID = EvidenceID("evid_invalid")
			},
		},
		{
			name: "invalid_result_digest",
			mutate: func(ev *EvidenceEnvelope) {
				ev.ResultDigest = Digest("invalid")
			},
		},
		{
			name: "invalid_provenance_digest",
			mutate: func(ev *EvidenceEnvelope) {
				ev.ProvenanceDigest = Digest("invalid")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evidence := *out.Evidence
			tt.mutate(&evidence)

			if failure := ValidateGovernedObject(&evidence); failure == nil {
				t.Fatal("invalid evidence accepted")
			}

			if failure := ValidateGovernedObject(out.Evidence); failure != nil {
				t.Fatal("original evidence unexpectedly modified")
			}
		})
	}
}

// DEC-IMPL-007: CV-017 containment semantics.
// Demonstrates rejection and replay containment in the
// bounded synthetic reference slice.
func TestO2CV017RejectedResultContainment(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	mock.Result.ObjectType = ObjectTypePolicyDecision

	out := e.Execute(in)

	if out.Decision != PolicyDeny ||
		out.Error == nil ||
		out.Error.Code != ErrorMalformedConnectorResult {
		t.Fatal("malformed connector result not rejected")
	}

	if out.Policy != nil ||
		out.Result != nil ||
		out.Evidence != nil {
		t.Fatal("rejected execution released governed material")
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("unexpected original invocation count")
	}

	if state := replayState(t, e, in); state != ReplayResultRejected {
		t.Fatalf("unexpected replay state: %s", state)
	}

	retry, retryMock := validFlow()
	replayed := e.Execute(retry)

	if replayed.Decision != PolicyDeny ||
		replayed.Error == nil ||
		replayed.Error.Code != ErrorReplayDetected {
		t.Fatal("replay was not rejected")
	}

	if replayed.Policy != nil ||
		replayed.Result != nil ||
		replayed.Evidence != nil {
		t.Fatal("replay released governed material")
	}

	if retryMock.InvocationCount() != 0 ||
		mock.InvocationCount() != 1 {
		t.Fatal("additional connector invocation detected")
	}

	if state := replayState(t, e, in); state != ReplayResultRejected {
		t.Fatal("original replay state changed")
	}
}
