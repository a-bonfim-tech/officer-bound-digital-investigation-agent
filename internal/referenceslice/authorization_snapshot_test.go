package referenceslice

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// snapshotConnector mutates caller-owned objects during invocation. It models
// in-process aliasing, not access by a real external connector.
type snapshotConnector struct {
	inner  *LocalMock
	mutate func()
}

func (c *snapshotConnector) Invoke(r ConnectorRequest) ConnectorResult {
	result := c.inner.Invoke(r)
	c.mutate()
	return result
}

// F2: evidence must cite the authorization that was evaluated.
func TestF2EvidenceCitesEvaluatedAuthorization(t *testing.T) {
	tests := map[string]func(*FlowInput){
		"grant_replaced":      func(in *FlowInput) { in.Grant.AuthorizationGrantID = "grant_00000000000000000000000000000099" },
		"delegation_replaced": func(in *FlowInput) { in.Delegation.DelegationID = "dlg_00000000000000000000000000000099" },
		"lists_changed": func(in *FlowInput) {
			in.Grant.Scopes[0] = "CHANGED"
			in.Delegation.PermittedActions[0] = "CHANGED"
			in.Delegation.PermittedConnectors[0] = "conn_00000000000000000000000000000099"
		},
		"capability_changed": func(in *FlowInput) { in.Capability.ConnectorID = "conn_00000000000000000000000000000099" },
		"grant_malformed":    func(in *FlowInput) { in.Grant.AuthorizationGrantID = "invalid" },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			in, mock := validFlow()
			grantID, delegationID := in.Grant.AuthorizationGrantID, in.Delegation.DelegationID
			in.Connector = &snapshotConnector{inner: mock, mutate: func() { mutate(&in) }}
			out := engine().Execute(in)
			if out.Decision != PolicyAllow || out.Policy == nil || out.Evidence == nil {
				t.Fatalf("unexpected outcome: %s %+v", out.Decision, out.Error)
			}
			if out.Policy.AuthorizationGrantID != grantID || out.Policy.DelegationID != delegationID {
				t.Fatal("policy does not cite the evaluated authorization")
			}
			if out.Evidence.AuthorizationGrantID != out.Policy.AuthorizationGrantID || out.Evidence.DelegationID != out.Policy.DelegationID {
				t.Fatalf("evidence cites %s/%s, policy cites %s/%s", out.Evidence.AuthorizationGrantID, out.Evidence.DelegationID, out.Policy.AuthorizationGrantID, out.Policy.DelegationID)
			}
		})
	}
}

// F2: the released result must not alias connector-owned memory.
func TestF2ReleasedResultIsIsolated(t *testing.T) {
	in, mock := validFlow()
	out := engine().Execute(in)
	if out.Decision != PolicyAllow || out.Result == nil {
		t.Fatalf("unexpected outcome: %+v", out.Error)
	}
	want := out.Result.ResultData[0]
	mock.Result.ResultData[0] = "changed-after-validation"
	if out.Result.ResultData[0] != want {
		t.Fatal("connector changed a validated result after release")
	}
}

// F2: a released outcome is independent of later input changes.
func TestF2ReleasedOutcomeIgnoresLaterInputChanges(t *testing.T) {
	in, _ := validFlow()
	out := engine().Execute(in)
	if out.Decision != PolicyAllow || out.Policy == nil || out.Evidence == nil {
		t.Fatalf("unexpected outcome: %+v", out.Error)
	}
	policy, evidence := *out.Policy, *out.Evidence
	in.Grant.AuthorizationGrantID = "grant_00000000000000000000000000000099"
	in.Delegation.DelegationID = "dlg_00000000000000000000000000000099"
	if *out.Policy != policy || *out.Evidence != evidence {
		t.Fatal("released outcome changed with the caller input")
	}
}

// F2 and O4: fault injection points must never be assigned outside tests.
func TestF2EvidenceFaultIsTestOnly(t *testing.T) {
	if e := engine(); e.evidenceFault != nil || e.digestFault != nil {
		t.Fatal("fault injection points must be nil by default")
	}
	isFault := func(name string) bool { return name == "evidenceFault" || name == "digestFault" }
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("source files unavailable: %v", err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.AssignStmt:
				for _, target := range node.Lhs {
					if sel, ok := target.(*ast.SelectorExpr); ok && isFault(sel.Sel.Name) {
						t.Errorf("%s assigns %s", name, sel.Sel.Name)
					}
				}
			case *ast.KeyValueExpr:
				if key, ok := node.Key.(*ast.Ident); ok && isFault(key.Name) {
					t.Errorf("%s sets %s", name, key.Name)
				}
			}
			return true
		})
	}
}
