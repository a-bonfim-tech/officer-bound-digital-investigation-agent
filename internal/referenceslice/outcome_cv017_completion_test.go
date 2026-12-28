package referenceslice

import "testing"

// CV-017: observable operation completion within the
// bounded synthetic reference slice.
//
// Audit events and replay state are completion indicators,
// not an independent external operation counter.
func TestO2ResolutionCV017NoCompletedOperation(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	mock.Result.ResultData = []NonEmptyASCII{
		"authorize me",
	}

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
		t.Fatal("governed material released")
	}

	completed := 0

	for _, event := range out.Audit {
		switch event.EventType {
		case AuditOperationCompleted:
			completed++
		case AuditEvidenceCreated:
			t.Fatal("evidence creation recorded")
		}
	}

	if completed != 0 {
		t.Fatalf("completion events=%d, want 0", completed)
	}

	if state := replayState(t, e, in); state != ReplayResultRejected {
		t.Fatalf("unexpected replay state: %s", state)
	}

	for _, target := range []ReplayState{
		ReplayCompleted,
		ReplayConnectorInvoked,
	} {
		failure := e.Store.Transition(
			in.Context.CaseID,
			in.Context.RequestID,
			target,
		)

		if failure == nil ||
			failure.Code != ErrorInternalInvariantFailure {
			t.Fatalf("prohibited transition accepted: %s", target)
		}

		if state := replayState(t, e, in); state != ReplayResultRejected {
			t.Fatal("rejected terminal state modified")
		}
	}

	retry, retryMock := validFlow()
	replayed := e.Execute(retry)

	if replayed.Decision != PolicyDeny ||
		replayed.Error == nil ||
		replayed.Error.Code != ErrorReplayDetected {
		t.Fatal("replay not rejected")
	}

	if replayed.Policy != nil ||
		replayed.Result != nil ||
		replayed.Evidence != nil {
		t.Fatal("replay released governed material")
	}

	if retryMock.InvocationCount() != 0 ||
		mock.InvocationCount() != 1 {
		t.Fatal("additional connector invocation")
	}

	for _, event := range replayed.Audit {
		if event.EventType == AuditOperationCompleted ||
			event.EventType == AuditEvidenceCreated {
			t.Fatal("replay recorded successful completion")
		}
	}

	t.Log("Connector invocations: 1")
	t.Log("Operation completion audit events: 0")
	t.Log("Evidence creation audit events: 0")
	t.Log("Rejected terminal state preservation: PASS")
	t.Log("Prohibited terminal transitions: PASS")
	t.Log("Additional connector invocations: 0")
}
