package referenceslice

import "testing"

// o2EvidenceFaultConnector injects a synchronous synthetic
// fault into a shared authorization fixture after invocation.
// It does not model real connector access to authorization data.
type o2EvidenceFaultConnector struct {
	inner *LocalMock
	grant *AuthorizationGrant
}

func (c *o2EvidenceFaultConnector) Invoke(
	req ConnectorRequest,
) ConnectorResult {
	result := c.inner.Invoke(req)
	c.grant.AuthorizationGrantID = GrantID("invalid")
	return result
}

// DEC-IMPL-007: O2-AC-05.
func TestO2ResolutionInvalidEvidenceAfterInvocation(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	originalGrantID := in.Grant.AuthorizationGrantID

	in.Connector = &o2EvidenceFaultConnector{
		inner: mock,
		grant: in.Grant,
	}

	out := e.Execute(in)

	// Restore the synthetic fixture before replay verification.
	in.Grant.AuthorizationGrantID = originalGrantID

	if mock.InvocationCount() != 1 {
		t.Fatalf("connector calls=%d, want 1",
			mock.InvocationCount())
	}

	if out.Decision != PolicyDeny ||
		out.Error == nil ||
		out.Error.Code != ErrorValidation {
		t.Fatalf("unexpected outcome: %+v", out)
	}

	if out.Policy != nil ||
		out.Result != nil ||
		out.Evidence != nil {
		t.Fatal("governed material released")
	}

	state, ok := e.Store.State(
		in.Context.CaseID,
		in.Context.RequestID,
	)

	if !ok || state != ReplayIndeterminateOutcome {
		t.Fatalf("state=%s present=%t, want INDETERMINATE_OUTCOME",
			state, ok)
	}

	if len(out.Audit) != 1 {
		t.Fatalf("audit events=%d, want 1", len(out.Audit))
	}

	event := out.Audit[0]

	if event.EventType != AuditValidationRejected {
		t.Fatalf("unexpected audit event: %s", event.EventType)
	}

	if event.ErrorCode == nil ||
		*event.ErrorCode != ErrorValidation {
		t.Fatal("incorrect audit error code")
	}

	if failure := ValidateGovernedObject(&event); failure != nil {
		t.Fatalf("invalid rejection audit: %v", failure)
	}

	replay := e.Execute(in)

	if replay.Decision != PolicyDeny ||
		replay.Error == nil ||
		replay.Error.Code != ErrorReplayDetected {
		t.Fatalf("replay not rejected: %+v", replay)
	}

	if replay.Policy != nil ||
		replay.Result != nil ||
		replay.Evidence != nil {
		t.Fatal("governed material released during replay")
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("replay caused an additional connector invocation")
	}

	state, ok = e.Store.State(
		in.Context.CaseID,
		in.Context.RequestID,
	)

	if !ok || state != ReplayIndeterminateOutcome {
		t.Fatal("replay modified the original terminal state")
	}

	t.Log("Post-invocation evidence rejection: PASS")
	t.Log("INDETERMINATE_OUTCOME: PASS")
	t.Log("Governed material containment: PASS")
	t.Log("Rejection audit validation: PASS")
	t.Log("Replay protection: PASS")
}
