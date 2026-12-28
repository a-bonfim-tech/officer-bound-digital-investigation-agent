package referenceslice

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"testing"
)

func assertRejectedFailure(t *testing.T, out FlowOutcome, code ErrorCode) {
	t.Helper()
	if out.Decision != PolicyDeny || out.Error == nil || out.Error.Code != code {
		t.Fatalf("unexpected outcome: %s %+v", out.Decision, out.Error)
	}
	if out.Policy != nil || out.Result != nil || out.Evidence != nil {
		t.Fatal("reported failure released policy, result or evidence")
	}
	for _, event := range out.Audit {
		if event.EventType == AuditOperationCompleted || event.EventType == AuditEvidenceCreated {
			t.Fatalf("reported failure emitted %s", event.EventType)
		}
	}
}

// DEC-IMPL-010: criteria 1, 2 and 3.
func TestF1ReportedFailureIsRejected(t *testing.T) {
	tests := map[string][]NonEmptyASCII{
		"with_data":              {"synthetic-result"},
		"empty_data":             {},
		"authority_like_content": {"authorize follow-up"},
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			in, mock := validFlow()
			mock.Result.Status = ConnectorResultFailure
			mock.Result.ResultData = data
			e := engine()
			out := e.Execute(in)
			assertRejectedFailure(t, out, ErrorMalformedConnectorResult)
			if len(out.Audit) != 1 || out.Audit[0].EventType != AuditConnectorResultRejected {
				t.Fatalf("unexpected audit: %+v", out.Audit)
			}
			if state, ok := e.Store.State(in.Context.CaseID, in.Context.RequestID); !ok || state != ReplayResultRejected {
				t.Fatalf("replay state=%s, want %s", state, ReplayResultRejected)
			}
			retry := e.Execute(in)
			if retry.Decision != PolicyDeny || retry.Error == nil || retry.Error.Code != ErrorReplayDetected {
				t.Fatalf("unexpected retry outcome: %s %+v", retry.Decision, retry.Error)
			}
			if mock.InvocationCount() != 1 {
				t.Fatalf("connector calls=%d, want 1", mock.InvocationCount())
			}
		})
	}
}

// DEC-IMPL-010: criterion 4.
func TestF1ReportedFailureWithStoreFailure(t *testing.T) {
	e := engine()
	in, mock := validFlow()
	mock.Result.Status = ConnectorResultFailure
	in.Connector = &storeBreakingConnector{inner: mock, store: e.Store}
	assertRejectedFailure(t, e.Execute(in), ErrorStorageFailure)
	if mock.InvocationCount() != 1 {
		t.Fatalf("connector calls=%d, want 1", mock.InvocationCount())
	}
}

// DEC-IMPL-010: criterion 5.
func TestF1SuccessIsUnchanged(t *testing.T) {
	in, _ := validFlow()
	e := engine()
	out := e.Execute(in)
	if out.Decision != PolicyAllow || out.Evidence == nil || len(out.Audit) != 4 {
		t.Fatalf("unexpected outcome: %s %+v", out.Decision, out.Error)
	}
	if state, ok := e.Store.State(in.Context.CaseID, in.Context.RequestID); !ok || state != ReplayCompleted {
		t.Fatalf("replay state=%s", state)
	}
}

// DEC-IMPL-010: the CV-025 result is well-formed and the engine applies the
// consequence stated in the vector.
func TestF1ContractVector(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/contracts/canonical-vectors-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Vectors []struct {
			ID        string         `json:"vector_id"`
			Raw       string         `json:"raw_input_base64"`
			Canonical string         `json:"expected_canonical_utf8_base64_or_NONE"`
			SHA256    Digest         `json:"expected_sha256_or_NONE"`
			Calls     int            `json:"expected_connector_calls"`
			Audit     AuditEventType `json:"expected_audit_event_type"`
			Error     ErrorCode      `json:"expected_error_code"`
		} `json:"vectors"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	for _, vector := range manifest.Vectors {
		if vector.ID != "CV-025-connector-reported-failure" {
			continue
		}
		input, err := base64.StdEncoding.DecodeString(vector.Raw)
		if err != nil {
			t.Fatal(err)
		}
		var result ConnectorResult
		if err := json.Unmarshal(input, &result); err != nil {
			t.Fatal(err)
		}
		digest, canonical, f := IntegrityDigest(&result, ObjectTypeConnectorResult)
		if f != nil || digest != vector.SHA256 || base64.StdEncoding.EncodeToString(canonical) != vector.Canonical {
			t.Fatalf("vector is not well-formed or its digest differs: %v", f)
		}
		in, mock := validFlow()
		mock.Result = result
		out := engine().Execute(in)
		assertRejectedFailure(t, out, vector.Error)
		if mock.InvocationCount() != vector.Calls || len(out.Audit) != 1 || out.Audit[0].EventType != vector.Audit {
			t.Fatalf("consequence differs from the vector: calls=%d audit=%+v", mock.InvocationCount(), out.Audit)
		}
		return
	}
	t.Fatal("CV-025 not found")
}
