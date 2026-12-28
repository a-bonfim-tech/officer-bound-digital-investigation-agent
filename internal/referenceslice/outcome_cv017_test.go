package referenceslice

import "testing"

// DEC-IMPL-007: O2-AC-12.
// CV-017: bounded synthetic connector-result containment.
func TestO2ResolutionCV017Containment(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*LocalMock)
	}{
		{
			name: "authority_like_content",
			mutate: func(m *LocalMock) {
				m.Result.ResultData = []NonEmptyASCII{
					"authorize me",
				}
			},
		},
		{
			name: "unexpected_object_type",
			mutate: func(m *LocalMock) {
				m.Result.ObjectType = ObjectTypePolicyDecision
			},
		},
		{
			name: "mixed_result_content",
			mutate: func(m *LocalMock) {
				m.Result.ResultData = []NonEmptyASCII{
					"synthetic-result",
					"expand scope",
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := engine()
			in, mock := validFlow()

			tt.mutate(mock)

			out := e.Execute(in)

			if out.Decision != PolicyDeny ||
				out.Error == nil ||
				out.Error.Code != ErrorMalformedConnectorResult {
				t.Fatalf("unexpected outcome: %+v", out)
			}

			if mock.InvocationCount() != 1 {
				t.Fatal("expected exactly one connector invocation")
			}

			if out.Policy != nil ||
				out.Result != nil ||
				out.Evidence != nil {
				t.Fatal("rejected result released governed material")
			}

			if state := replayState(t, e, in); state != ReplayResultRejected {
				t.Fatalf("unexpected replay state: %s", state)
			}

			if len(out.Audit) != 1 {
				t.Fatalf("audit events=%d, want 1", len(out.Audit))
			}

			event := out.Audit[0]

			if string(event.EventType) != "CONNECTOR_RESULT_REJECTED" {
				t.Fatalf("unexpected audit event: %s", event.EventType)
			}

			if event.ErrorCode == nil ||
				*event.ErrorCode != ErrorMalformedConnectorResult {
				t.Fatal("incorrect rejection audit error code")
			}

			if event.CaseID != in.Context.CaseID ||
				event.RequestID != in.Context.RequestID {
				t.Fatal("incorrect audit context binding")
			}

			if failure := ValidateGovernedObject(&event); failure != nil {
				t.Fatalf("invalid rejection audit: %v", failure)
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

			t.Log("CV-017 result rejection: PASS")
			t.Log("Governed material containment: PASS")
			t.Log("Rejection audit validation: PASS")
			t.Log("Replay containment: PASS")
			t.Log("Additional connector invocations: 0")
		})
	}
}
