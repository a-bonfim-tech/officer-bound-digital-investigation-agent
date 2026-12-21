package referenceslice

import (
	"errors"
	"testing"
)

func o1LifecycleCandidates(start, count int) []AuditEventID {
	ids := make([]AuditEventID, count)

	for i := range ids {
		ids[i] = o1ID(start + i)
	}

	return ids
}

func o1AssertLifecycleSuccess(
	t *testing.T,
	out FlowOutcome,
	mock *LocalMock,
) {
	t.Helper()

	if out.Decision != PolicyAllow ||
		out.Error != nil ||
		out.Policy == nil ||
		out.Result == nil ||
		out.Evidence == nil {
		t.Fatalf("unexpected successful outcome: %v", out.Error)
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("expected exactly one connector invocation")
	}

	if len(out.Audit) != 4 {
		t.Fatalf("audit events=%d, want 4", len(out.Audit))
	}

	seen := make(map[AuditEventID]bool)

	for _, event := range out.Audit {
		if failure := ValidateGovernedObject(&event); failure != nil {
			t.Fatalf("invalid governed event: %v", failure)
		}

		if seen[event.AuditEventID] {
			t.Fatal("duplicate audit identifier")
		}

		seen[event.AuditEventID] = true
	}
}

// DEC-IMPL-006: producer-controlled generation.
func TestAuditIdentifiersCallerIndependence(t *testing.T) {
	for _, callerID := range []AuditEventID{
		o1ID(9001),
		o1ID(9002),
	} {
		t.Run(string(callerID), func(t *testing.T) {
			e := engine()
			in, mock := validFlow()

			in.AuditEventID = callerID

			g := &o1Generator{
				ids: o1LifecycleCandidates(100, 5),
			}

			r := &o1Registry{
				used: make(map[AuditEventID]bool),
			}

			e.auditIDs = &AuditIDProducer{
				generator: g,
				registry:  r,
			}

			out := e.Execute(in)

			o1AssertLifecycleSuccess(t, out, mock)

			for i, event := range out.Audit {
				if event.AuditEventID != o1ID(101+i) {
					t.Fatal("event did not use producer candidate")
				}

				if event.AuditEventID == callerID {
					t.Fatal("caller identifier propagated")
				}

				if !r.used[event.AuditEventID] {
					t.Fatal("emitted identifier not reserved")
				}
			}

			if g.calls != 5 || r.calls != 5 {
				t.Fatal("unexpected generation or reservation count")
			}
		})
	}
}

// A valid caller identifier may independently coincide
// with a producer-generated candidate. Origin and
// reservation, rather than inequality alone, are tested.
func TestAuditIdentifiersCallerCoincidence(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	in.AuditEventID = o1ID(201)

	g := &o1Generator{
		ids: o1LifecycleCandidates(200, 5),
	}

	r := &o1Registry{
		used: make(map[AuditEventID]bool),
	}

	e.auditIDs = &AuditIDProducer{
		generator: g,
		registry:  r,
	}

	out := e.Execute(in)

	o1AssertLifecycleSuccess(t, out, mock)

	if g.calls != 5 || r.calls != 5 {
		t.Fatal("producer generation or reservation bypassed")
	}

	for i, event := range out.Audit {
		if event.AuditEventID != o1ID(201+i) {
			t.Fatal("unexpected producer identifier")
		}

		if !r.used[event.AuditEventID] {
			t.Fatal("identifier not reserved")
		}
	}

	t.Logf(
		"caller=%s generated=%s coincidence=%t",
		in.AuditEventID,
		out.Audit[0].AuditEventID,
		in.AuditEventID == out.Audit[0].AuditEventID,
	)
}

type o1LifecycleObservingConnector struct {
	inner   *LocalMock
	observe func()
}

func (c *o1LifecycleObservingConnector) Invoke(
	req ConnectorRequest,
) ConnectorResult {
	c.observe()

	return c.inner.Invoke(req)
}

// DEC-IMPL-006: O1-AC-06.
// Observe reservations at the actual invocation boundary.
func TestAuditIdentifiersReservedBeforeInvoke(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	g := &o1Generator{
		ids: o1LifecycleCandidates(300, 5),
	}

	r := &memoryAuditIDRegistry{}

	e.auditIDs = &AuditIDProducer{
		generator: g,
		registry:  r,
	}

	observed := false

	in.Connector = &o1LifecycleObservingConnector{
		inner: mock,
		observe: func() {
			observed = true

			if g.calls != 5 {
				t.Fatal("generation incomplete at invocation")
			}

			r.mu.Lock()
			defer r.mu.Unlock()

			if len(r.used) != 5 {
				t.Fatal("reservation incomplete at invocation")
			}

			for _, id := range o1LifecycleCandidates(300, 5) {
				if _, exists := r.used[id]; !exists {
					t.Fatal("required identifier not reserved")
				}
			}

			if state := replayState(t, e, in); state != ReplayConnectorInvoked {
				t.Fatalf("unexpected invocation state: %s", state)
			}
		},
	}

	out := e.Execute(in)

	o1AssertLifecycleSuccess(t, out, mock)

	if !observed {
		t.Fatal("invocation boundary was not observed")
	}

	for i, event := range out.Audit {
		if event.AuditEventID != o1ID(301+i) {
			t.Fatal("unexpected emitted identifier")
		}
	}

	t.Log("five identifiers reserved before connector invocation")
}

// DEC-IMPL-006: O1-AC-03, AC-13, AC-14.
func TestAuditIdentifiersIndependentRequests(t *testing.T) {
	e := engine()

	g := &o1Generator{
		ids: o1LifecycleCandidates(400, 10),
	}

	r := &memoryAuditIDRegistry{}

	e.auditIDs = &AuditIDProducer{
		generator: g,
		registry:  r,
	}

	seen := make(map[AuditEventID]bool)

	for i := 0; i < 2; i++ {
		in, mock := validFlow()

		if i == 1 {
			caseID := CaseID(
				"case_00000000000000000000000000000002",
			)

			requestID := RequestID(
				"req_00000000000000000000000000000002",
			)

			in.Case.CaseID = caseID
			in.Context.CaseID = caseID
			in.Grant.CaseID = caseID
			in.Delegation.CaseID = caseID

			in.Context.RequestID = requestID
			in.Request.RequestID = requestID

			digest, _, failure := IntegrityDigest(
				&in.Context,
				ObjectTypeAuthorizationContext,
			)

			if failure != nil {
				t.Fatal(failure)
			}

			in.Request.CanonicalInputHash = digest
		}

		out := e.Execute(in)

		o1AssertLifecycleSuccess(t, out, mock)

		for _, event := range out.Audit {
			if event.CaseID != in.Context.CaseID ||
				event.RequestID != in.Context.RequestID {
				t.Fatal("audit context binding mismatch")
			}

			if seen[event.AuditEventID] {
				t.Fatal("identifier reused across requests")
			}

			seen[event.AuditEventID] = true
		}

		if state := replayState(t, e, in); state != ReplayCompleted {
			t.Fatalf("unexpected replay state: %s", state)
		}
	}

	if len(seen) != 8 {
		t.Fatalf("distinct identifiers=%d, want 8", len(seen))
	}

	if g.calls != 10 {
		t.Fatalf("generator calls=%d, want 10", g.calls)
	}

	t.Logf("independent requests=2 distinct audit IDs=%d", len(seen))
}

// DEC-IMPL-006: O1-AC-11.
// Previously emitted identifiers remain unchanged
// and unavailable for subsequent reservation.
func TestAuditIdentifiersEmittedIDImmutability(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	g := &o1Generator{
		ids: o1LifecycleCandidates(500, 5),
	}

	r := &memoryAuditIDRegistry{}

	e.auditIDs = &AuditIDProducer{
		generator: g,
		registry:  r,
	}

	first := e.Execute(in)

	o1AssertLifecycleSuccess(t, first, mock)

	snapshot := make([]AuditEventID, len(first.Audit))

	for i, event := range first.Audit {
		snapshot[i] = event.AuditEventID
	}

	// Force collisions with all previously emitted IDs.
	g.ids = append([]AuditEventID(nil), snapshot...)
	g.ids = append(g.ids, o1ID(600))

	second := e.Execute(in)

	if second.Decision != PolicyDeny ||
		second.Error == nil ||
		second.Error.Code != ErrorReplayDetected {
		t.Fatal("replay was not rejected")
	}

	if len(second.Audit) != 1 ||
		second.Audit[0].AuditEventID != o1ID(600) {
		t.Fatal("collision recovery did not produce fresh ID")
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("replay invoked connector")
	}

	for i, event := range first.Audit {
		if event.AuditEventID != snapshot[i] {
			t.Fatal("previously emitted identifier modified")
		}

		ok, err := r.Reserve(snapshot[i])

		if err != nil || ok {
			t.Fatal("previously emitted identifier became reusable")
		}
	}

	// The unused rejection identifier from the successful
	// execution must also remain reserved.
	ok, err := r.Reserve(o1ID(500))

	if err != nil || ok {
		t.Fatal("unused reserved identifier became reusable")
	}

	if g.calls != 10 {
		t.Fatalf("generator calls=%d, want 10", g.calls)
	}

	// Exhaustion must not permit reuse of an emitted ID.
	g.ids = nil
	g.err = errors.New("synthetic generator exhausted")

	for i := 0; i < 8; i++ {
		g.ids = append(g.ids, snapshot[0])
	}

	third := e.Execute(in)

	if third.Decision != PolicyDeny ||
		third.Error == nil ||
		third.Error.Code != ErrorInternalInvariantFailure ||
		len(third.Audit) != 0 ||
		third.Policy != nil ||
		third.Result != nil ||
		third.Evidence != nil {
		t.Fatal("collision exhaustion did not fail closed")
	}

	if mock.InvocationCount() != 1 {
		t.Fatal("connector invoked after collision exhaustion")
	}

	if state := replayState(t, e, in); state != ReplayCompleted {
		t.Fatal("completed replay record modified")
	}

	for i, event := range first.Audit {
		if event.AuditEventID != snapshot[i] {
			t.Fatal("original audit identifier modified")
		}
	}

	t.Log("previously emitted identifiers preserved and not reusable")
}
