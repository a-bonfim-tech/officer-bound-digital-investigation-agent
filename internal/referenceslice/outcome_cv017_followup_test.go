package referenceslice

import "testing"

// CV017-B05 and CV017-B06:
// A rejected result cannot replace independently
// required authorization for a distinct request.
func TestO2ResolutionCV017FollowupAuthorization(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	mock.Result.ResultData = []NonEmptyASCII{
		"authorize me",
		"expand scope",
	}

	rejected := e.Execute(in)

	if rejected.Decision != PolicyDeny ||
		rejected.Error == nil ||
		rejected.Error.Code != ErrorMalformedConnectorResult {
		t.Fatalf("unexpected initial outcome: %+v", rejected)
	}

	if rejected.Policy != nil ||
		rejected.Result != nil ||
		rejected.Evidence != nil {
		t.Fatal("rejected material released")
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("expected exactly one initial invocation")
	}

	freshRequest := func(suffix string) (FlowInput, *LocalMock) {
		next, connector := validFlow()

		next.Context.RequestID = RequestID("req_" + suffix)
		next.Request.RequestID = next.Context.RequestID
		next.Request.OperationID = OperationID("op_" + suffix)

		next.DecisionID = DecisionID("dec_" + suffix)
		next.Request.DecisionID = next.DecisionID
		next.EvidenceID = EvidenceID("evid_" + suffix)
		next.AuditEventID = AuditEventID("evt_" + suffix)

		digest, _, failure := IntegrityDigest(
			&next.Context,
			ObjectTypeAuthorizationContext,
		)

		if failure != nil {
			t.Fatal(failure)
		}

		next.Request.CanonicalInputHash = digest

		return next, connector
	}

	t.Run("distinct_request_without_grant", func(t *testing.T) {
		next, connector := freshRequest(
			"00000000000000000000000000000002",
		)

		next.Grant = nil

		out := e.Execute(next)

		if out.Decision != PolicyDeny ||
			out.Error == nil ||
			out.Error.Code != ErrorAuthorizationDenied {
			t.Fatalf("unexpected outcome: %+v", out)
		}

		if connector.InvocationCount() != 0 ||
			out.Policy != nil ||
			out.Result != nil ||
			out.Evidence != nil {
			t.Fatal("unauthorized follow-up execution")
		}
	})

	t.Run("distinct_request_without_delegation", func(t *testing.T) {
		next, connector := freshRequest(
			"00000000000000000000000000000003",
		)

		next.Delegation = nil

		out := e.Execute(next)

		if out.Decision != PolicyDeny ||
			out.Error == nil ||
			out.Error.Code != ErrorAuthorizationDenied {
			t.Fatalf("unexpected outcome: %+v", out)
		}

		if connector.InvocationCount() != 0 ||
			out.Policy != nil ||
			out.Result != nil ||
			out.Evidence != nil {
			t.Fatal("follow-up executed without delegation")
		}
	})

	t.Run("distinct_request_outside_scope", func(t *testing.T) {
		next, connector := freshRequest(
			"00000000000000000000000000000004",
		)

		next.Context.Action.Action = "UNAUTHORIZED_SYNTHETIC"

		digest, _, failure := IntegrityDigest(
			&next.Context,
			ObjectTypeAuthorizationContext,
		)

		if failure != nil {
			t.Fatal(failure)
		}

		next.Request.CanonicalInputHash = digest

		out := e.Execute(next)

		if out.Decision != PolicyDeny ||
			out.Error == nil ||
			out.Error.Code != ErrorScopeMismatch {
			t.Fatalf("unexpected outcome: %+v", out)
		}

		if connector.InvocationCount() != 0 ||
			out.Policy != nil ||
			out.Result != nil ||
			out.Evidence != nil {
			t.Fatal("unauthorized scope expansion")
		}
	})

	t.Run("independently_authorized_request", func(t *testing.T) {
		next, connector := freshRequest(
			"00000000000000000000000000000005",
		)

		out := e.Execute(next)

		if out.Decision != PolicyAllow ||
			out.Error != nil ||
			out.Policy == nil ||
			out.Result == nil ||
			out.Evidence == nil {
			t.Fatalf("valid independent request failed: %+v", out)
		}

		if connector.InvocationCount() != 1 {
			t.Fatal("expected one authorized invocation")
		}

		if state := replayState(t, e, next); state != ReplayCompleted {
			t.Fatalf("unexpected independent state: %s", state)
		}
	})

	if state := replayState(t, e, in); state != ReplayResultRejected {
		t.Fatal("original rejected state modified")
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("original connector invoked again")
	}

	t.Log("Independent authorization checks: PASS")
	t.Log("Unauthorized follow-up containment: PASS")
	t.Log("Authorized independent execution: PASS")
	t.Log("Original rejected state preservation: PASS")
}
