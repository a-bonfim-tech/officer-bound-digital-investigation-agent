package referenceslice

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"testing"
)

// rebuildProvenance follows the contract section "Evidence digests" using only
// data available to a verifier.
func rebuildProvenance(t *testing.T, out FlowOutcome, request ConnectorRequest) ProvenanceRecord {
	t.Helper()
	policy, _, f := IntegrityDigest(out.Policy, ObjectTypePolicyDecision)
	if f != nil {
		t.Fatal(f)
	}
	req, _, f := IntegrityDigest(&request, ObjectTypeConnectorRequest)
	if f != nil {
		t.Fatal(f)
	}
	return ProvenanceRecord{SchemaVersion: SchemaVersion, ObjectType: ObjectTypeProvenanceRecord, Producer: "obdia-reference-slice", ProducerVersion: "1", SourceDigests: []Digest{policy, req}, PriorLinkDigest: out.Policy.CanonicalInputHash, CreatedAt: out.Evidence.CreatedAt}
}

func executeAllowed(t *testing.T, in FlowInput) FlowOutcome {
	t.Helper()
	out := engine().Execute(in)
	if out.Decision != PolicyAllow || out.Evidence == nil || out.Policy == nil || out.Result == nil {
		t.Fatalf("unexpected outcome: %s %+v", out.Decision, out.Error)
	}
	return out
}

// DEC-IMPL-008: criteria 1 and 7.
func TestO4DigestsAreReproducible(t *testing.T) {
	in, _ := validFlow()
	out := executeAllowed(t, in)
	if !VerifyIntegrity(out.Result, ObjectTypeConnectorResult, out.Evidence.ResultDigest) {
		t.Error("result_digest is not the governed digest of the connector result")
	}
	record := rebuildProvenance(t, out, in.Request)
	if !VerifyIntegrity(&record, ObjectTypeProvenanceRecord, out.Evidence.ProvenanceDigest) {
		t.Error("provenance_digest cannot be rebuilt from its documented inputs")
	}
}

// DEC-IMPL-008: criterion 2.
func TestO4CrossPurposeResultYieldsDistinctDigests(t *testing.T) {
	in, mock := validFlow()
	mock.Result.ResultData = []NonEmptyASCII{NonEmptyASCII(in.DecisionID), NonEmptyASCII(in.Request.OperationID)}
	out := executeAllowed(t, in)
	if out.Evidence.ResultDigest == out.Evidence.ProvenanceDigest {
		t.Fatal("result_digest equals provenance_digest")
	}
}

// DEC-IMPL-008: criterion 3.
func TestO4ResultDigestCoversEveryField(t *testing.T) {
	in, _ := validFlow()
	out := executeAllowed(t, in)
	tests := map[string]func(*ConnectorResult){
		"connector_id": func(r *ConnectorResult) { r.ConnectorID = "conn_00000000000000000000000000000099" },
		"request_id":   func(r *ConnectorResult) { r.RequestID = "req_00000000000000000000000000000099" },
		"operation_id": func(r *ConnectorResult) { r.OperationID = "op_00000000000000000000000000000099" },
		"status":       func(r *ConnectorResult) { r.Status = ConnectorResultFailure },
		"result_data":  func(r *ConnectorResult) { r.ResultData = []NonEmptyASCII{"other"} },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			changed := *out.Result
			mutate(&changed)
			digest, _, f := IntegrityDigest(&changed, ObjectTypeConnectorResult)
			if f != nil {
				t.Fatal(f)
			}
			if digest == out.Evidence.ResultDigest {
				t.Fatal("change is not visible in result_digest")
			}
		})
	}
}

// DEC-IMPL-008: criterion 4.
func TestO4ProvenanceDigestCoversItsSources(t *testing.T) {
	base, _ := validFlow()
	want := executeAllowed(t, base).Evidence.ProvenanceDigest
	bindContext := func(t *testing.T, in *FlowInput) {
		t.Helper()
		digest, _, f := IntegrityDigest(&in.Context, ObjectTypeAuthorizationContext)
		if f != nil {
			t.Fatal(f)
		}
		in.Request.CanonicalInputHash = digest
	}
	t.Run("decision", func(t *testing.T) {
		in, _ := validFlow()
		in.DecisionID = "dec_00000000000000000000000000000099"
		in.Request.DecisionID = in.DecisionID
		if executeAllowed(t, in).Evidence.ProvenanceDigest == want {
			t.Fatal("decision change is not visible")
		}
	})
	t.Run("request", func(t *testing.T) {
		in, _ := validFlow()
		in.Request.OperationID = "op_00000000000000000000000000000099"
		if executeAllowed(t, in).Evidence.ProvenanceDigest == want {
			t.Fatal("request change is not visible")
		}
	})
	t.Run("context", func(t *testing.T) {
		in, _ := validFlow()
		in.Context.Action.Target = "other-synthetic-target"
		bindContext(t, &in)
		if executeAllowed(t, in).Evidence.ProvenanceDigest == want {
			t.Fatal("context change is not visible")
		}
	})
	t.Run("time", func(t *testing.T) {
		in, _ := validFlow()
		out := executeAllowed(t, in)
		record := rebuildProvenance(t, out, in.Request)
		record.CreatedAt = ts("2026-08-12T10:00:00.001Z")
		if VerifyIntegrity(&record, ObjectTypeProvenanceRecord, want) {
			t.Fatal("time change is not visible")
		}
	})
}

// DEC-IMPL-008: criterion 8. The vectors must match the values of the
// reference flow and the raw input stored in the governed manifest.
func TestO4GoldenVectors(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/contracts/canonical-vectors-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Vectors []struct {
			ID        string     `json:"vector_id"`
			Type      ObjectType `json:"object_type"`
			Raw       string     `json:"raw_input_base64"`
			Canonical string     `json:"expected_canonical_utf8_base64_or_NONE"`
			SHA256    Digest     `json:"expected_sha256_or_NONE"`
		} `json:"vectors"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	in, _ := validFlow()
	out := executeAllowed(t, in)
	expected := map[string]struct {
		object any
		digest Digest
	}{
		"CV-023-connector-result-digest":  {&ConnectorResult{}, out.Evidence.ResultDigest},
		"CV-024-provenance-record-digest": {&ProvenanceRecord{}, out.Evidence.ProvenanceDigest},
	}
	found := 0
	for _, vector := range manifest.Vectors {
		want, ok := expected[vector.ID]
		if !ok {
			continue
		}
		found++
		input, err := base64.StdEncoding.DecodeString(vector.Raw)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(input, want.object); err != nil {
			t.Fatal(err)
		}
		digest, canonical, f := IntegrityDigest(want.object, vector.Type)
		if f != nil {
			t.Fatal(f)
		}
		if base64.StdEncoding.EncodeToString(canonical) != vector.Canonical || digest != vector.SHA256 {
			t.Errorf("%s: canonical bytes or digest differ from the vector", vector.ID)
		}
		if vector.SHA256 != want.digest {
			t.Errorf("%s: vector %s, engine %s", vector.ID, vector.SHA256, want.digest)
		}
	}
	if found != len(expected) {
		t.Fatalf("found %d of %d golden vectors", found, len(expected))
	}
}

// DEC-IMPL-008: criteria 5 and 6.
func TestO4DigestFailuresFailClosed(t *testing.T) {
	tests := []struct {
		object ObjectType
		calls  int
		state  ReplayState
	}{
		{ObjectTypePolicyDecision, 0, ReplayDenied},
		{ObjectTypeConnectorRequest, 0, ReplayDenied},
		{ObjectTypeProvenanceRecord, 0, ReplayDenied},
		{ObjectTypeConnectorResult, 1, ReplayIndeterminateOutcome},
	}
	for _, tc := range tests {
		t.Run(string(tc.object), func(t *testing.T) {
			in, mock := validFlow()
			e := engine()
			e.digestFault = func(objectType ObjectType) *ValidationError {
				if objectType == tc.object {
					return validationFailure(ErrorIntegrityFailure, "synthetic digest failure")
				}
				return nil
			}
			out := e.Execute(in)
			if out.Decision != PolicyDeny || out.Error == nil || out.Error.Code != ErrorIntegrityFailure {
				t.Fatalf("unexpected outcome: %s %+v", out.Decision, out.Error)
			}
			if out.Policy != nil || out.Result != nil || out.Evidence != nil {
				t.Fatal("failed flow released policy, result or evidence")
			}
			if mock.InvocationCount() != tc.calls {
				t.Fatalf("connector calls=%d, want %d", mock.InvocationCount(), tc.calls)
			}
			if state, ok := e.Store.State(in.Context.CaseID, in.Context.RequestID); !ok || state != tc.state {
				t.Fatalf("replay state=%s, want %s", state, tc.state)
			}
		})
	}
}
