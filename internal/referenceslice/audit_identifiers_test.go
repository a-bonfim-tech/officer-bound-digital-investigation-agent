package referenceslice

import "testing"

// DEC-IMPL-006: O1-AC-01, AC-07, AC-13, AC-14, AC-15.
func TestAuditIdentifiersSuccessfulFlow(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	out := e.Execute(in)

	if out.Decision != PolicyAllow || out.Error != nil {
		t.Fatalf("expected successful flow: %+v", out.Error)
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("expected exactly one connector invocation")
	}

	if out.Evidence == nil {
		t.Fatal("expected evidence")
	}

	wantTypes := []string{
		"AUTHORIZATION_ALLOWED",
		"CONNECTOR_INVOKED",
		"OPERATION_COMPLETED",
		"EVIDENCE_CREATED",
	}

	if len(out.Audit) != len(wantTypes) {
		t.Fatalf("audit events=%d, want 4", len(out.Audit))
	}

	seen := make(map[AuditEventID]bool)

	for i, event := range out.Audit {
		if failure := ValidateAuditEventID(event.AuditEventID); failure != nil {
			t.Errorf("invalid audit identifier: %v", failure)
		}

		if seen[event.AuditEventID] {
			t.Errorf("duplicate audit identifier: %s", event.AuditEventID)
		}
		seen[event.AuditEventID] = true

		if event.CaseID != in.Context.CaseID {
			t.Error("case binding mismatch")
		}

		if event.RequestID != in.Context.RequestID {
			t.Error("request binding mismatch")
		}

		if string(event.EventType) != wantTypes[i] {
			t.Errorf("event type=%s, want %s",
				event.EventType, wantTypes[i])
		}
	}

	t.Logf("events=%d distinct_ids=%d",
		len(out.Audit), len(seen))
}

// DEC-IMPL-006: O1-AC-02, AC-03, AC-08, AC-11.
func TestAuditIdentifiersAcrossReplayAttempts(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	first := e.Execute(in)

	if first.Decision != PolicyAllow || len(first.Audit) != 4 {
		t.Fatal("initial execution must succeed with four audit events")
	}

	originalIDs := make([]AuditEventID, len(first.Audit))
	for i, event := range first.Audit {
		originalIDs[i] = event.AuditEventID
	}

	second := e.Execute(in)
	third := e.Execute(in)

	for _, out := range []FlowOutcome{second, third} {
		if out.Decision != PolicyDeny ||
			out.Error == nil ||
			out.Error.Code != ErrorReplayDetected {
			t.Fatal("replay must be rejected")
		}

		if len(out.Audit) != 1 {
			t.Fatal("expected one rejection audit")
		}

		if out.Evidence != nil {
			t.Fatal("replay released evidence")
		}
	}

	seen := make(map[AuditEventID]bool)
	total := 0

	for _, out := range []FlowOutcome{first, second, third} {
		for _, event := range out.Audit {
			total++

			if failure := ValidateAuditEventID(event.AuditEventID); failure != nil {
				t.Errorf("invalid audit identifier: %v", failure)
			}

			if seen[event.AuditEventID] {
				t.Errorf("duplicate audit identifier: %s", event.AuditEventID)
			}

			seen[event.AuditEventID] = true
		}
	}

	if total != 6 || len(seen) != 6 {
		t.Errorf("events=%d distinct_ids=%d, want 6/6",
			total, len(seen))
	}

	for i, event := range first.Audit {
		if event.AuditEventID != originalIDs[i] {
			t.Error("previously emitted identifier changed")
		}
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("replay protection regression")
	}

	if state := replayState(t, e, in); state != ReplayCompleted {
		t.Fatalf("replay state=%s, want COMPLETED", state)
	}
}

// DEC-IMPL-006: O1-AC-17, AC-18, AC-19.
func TestAuditIdentifiersInvalidCallerInput(t *testing.T) {
	for _, invalid := range []AuditEventID{
		"",
		"evt_invalid",
		"evt_short",
		"evt_0000000000000000000000000000000G",
	} {
		t.Run(string(invalid), func(t *testing.T) {
			e := engine()
			in, mock := validFlow()

			in.AuditEventID = invalid

			out := e.Execute(in)

			if out.Decision != PolicyDeny ||
				out.Error == nil ||
				out.Error.Code != ErrorValidation {
				t.Fatal("invalid caller identifier must be rejected")
			}

			if mock.InvocationCount() != 0 {
				t.Fatal("unexpected connector invocation")
			}

			if out.Policy != nil ||
				out.Result != nil ||
				out.Evidence != nil {
				t.Fatal("unexpected authorization material or evidence")
			}

			if len(out.Audit) != 1 {
				t.Fatal("expected one rejection audit")
			}

			event := out.Audit[0]

			if failure := ValidateAuditEventID(event.AuditEventID); failure != nil {
				t.Errorf("invalid rejection identifier: %v", failure)
			}

			if event.AuditEventID == invalid {
				t.Error("caller identifier reused in rejection audit")
			}

			if string(event.EventType) != "VALIDATION_REJECTED" {
				t.Errorf("unexpected event type: %s", event.EventType)
			}
		})
	}
}
