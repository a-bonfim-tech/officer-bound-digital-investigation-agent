package referenceslice

import (
	"errors"
	"fmt"
	"testing"
)

type o1Generator struct {
	ids   []AuditEventID
	calls int
	err   error
}

func (g *o1Generator) Generate() (AuditEventID, error) {
	g.calls++

	if len(g.ids) == 0 {
		return "", g.err
	}

	id := g.ids[0]
	g.ids = g.ids[1:]

	return id, nil
}

type o1Registry struct {
	used   map[AuditEventID]bool
	calls  int
	failAt int
}

func (r *o1Registry) Reserve(id AuditEventID) (bool, error) {
	r.calls++

	if r.failAt > 0 && r.calls >= r.failAt {
		return false, errors.New("synthetic registry failure")
	}

	if r.used[id] {
		return false, nil
	}

	r.used[id] = true
	return true, nil
}

func o1ID(n int) AuditEventID {
	return AuditEventID(fmt.Sprintf("evt_%032x", n))
}

// DEC-IMPL-006: O1-AC-05.
func TestAuditIdentifiersCollisionRecovery(t *testing.T) {
	g := &o1Generator{
		ids: []AuditEventID{o1ID(1), o1ID(2)},
	}

	r := &o1Registry{
		used: map[AuditEventID]bool{o1ID(1): true},
	}

	p := &AuditIDProducer{generator: g, registry: r}

	ids, err := p.ReserveIDs(1)

	if err != nil {
		t.Fatalf("recoverable collision rejected: %v", err)
	}

	if len(ids) != 1 || ids[0] != o1ID(2) {
		t.Fatalf("unexpected identifiers: %v", ids)
	}

	if g.calls != 2 || r.calls != 2 {
		t.Fatal("collision recovery was not exercised")
	}

	if !r.used[o1ID(2)] {
		t.Fatal("returned identifier was not reserved")
	}
}

// DEC-IMPL-006: O1-AC-05, AC-06.
func TestAuditIdentifiersCollisionExhaustion(t *testing.T) {
	g := &o1Generator{
		err: errors.New("generator exhausted"),
	}

	for i := 0; i < 9; i++ {
		g.ids = append(g.ids, o1ID(1))
	}

	r := &o1Registry{
		used: map[AuditEventID]bool{o1ID(1): true},
	}

	p := &AuditIDProducer{generator: g, registry: r}

	ids, err := p.ReserveIDs(1)

	if err == nil || len(ids) != 0 {
		t.Fatal("collision exhaustion must fail closed")
	}

	if g.calls != 8 || r.calls != 8 {
		t.Errorf("generation calls=%d reservation calls=%d, want 8/8",
			g.calls, r.calls)
	}
}

// DEC-IMPL-006: O1-AC-06.
func TestAuditIdentifiersGeneratorFailure(t *testing.T) {
	g := &o1Generator{
		err: errors.New("synthetic generator failure"),
	}

	r := &o1Registry{
		used: make(map[AuditEventID]bool),
	}

	p := &AuditIDProducer{generator: g, registry: r}

	ids, err := p.ReserveIDs(1)

	if err == nil || len(ids) != 0 {
		t.Fatal("generator failure must fail closed")
	}

	if g.calls != 1 || r.calls != 0 {
		t.Error("generator failure path was not exercised")
	}
}

// DEC-IMPL-006: O1-AC-06.
func TestAuditIdentifiersReservationFailure(t *testing.T) {
	g := &o1Generator{
		ids: []AuditEventID{o1ID(1)},
	}

	r := &o1Registry{
		used:   make(map[AuditEventID]bool),
		failAt: 1,
	}

	p := &AuditIDProducer{generator: g, registry: r}

	ids, err := p.ReserveIDs(1)

	if err == nil || len(ids) != 0 {
		t.Fatal("registry failure must fail closed")
	}

	if g.calls != 1 || r.calls != 1 {
		t.Error("registry failure path was not exercised")
	}
}

// DEC-IMPL-006: O1-AC-05, AC-06, AC-11.
func TestAuditIdentifiersPartialReservation(t *testing.T) {
	g := &o1Generator{
		ids: []AuditEventID{o1ID(1), o1ID(2)},
		err: errors.New("synthetic generator failure"),
	}

	r := &o1Registry{
		used: make(map[AuditEventID]bool),
	}

	p := &AuditIDProducer{generator: g, registry: r}

	ids, err := p.ReserveIDs(4)

	if err == nil || len(ids) != 0 {
		t.Fatal("partial batch must not be returned as successful")
	}

	if !r.used[o1ID(1)] || !r.used[o1ID(2)] {
		t.Fatal("previously reserved identifiers must remain reserved")
	}

	if g.calls != 3 || r.calls != 2 {
		t.Error("partial reservation path was not exercised")
	}
}

// DEC-IMPL-006: O1-AC-07.
func TestAuditIdentifiersInvalidGeneratedCandidate(t *testing.T) {
	g := &o1Generator{
		ids: []AuditEventID{"evt_invalid"},
		err: errors.New("generator exhausted"),
	}

	r := &o1Registry{
		used: make(map[AuditEventID]bool),
	}

	p := &AuditIDProducer{generator: g, registry: r}

	ids, err := p.ReserveIDs(1)

	if err == nil || len(ids) != 0 {
		t.Fatal("invalid generated candidate accepted")
	}

	if g.calls == 0 {
		t.Fatal("generator was not exercised")
	}

	if r.calls != 0 || len(r.used) != 0 {
		t.Fatal("invalid candidate reached the registry")
	}
}

// DEC-IMPL-006: O1-AC-06.
func TestAuditIdentifiersEngineGeneratorFailure(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	g := &o1Generator{
		err: errors.New("synthetic generator failure"),
	}

	r := &o1Registry{
		used: make(map[AuditEventID]bool),
	}

	e.auditIDs = &AuditIDProducer{generator: g, registry: r}

	out := e.Execute(in)

	if out.Decision != PolicyDeny || out.Error == nil {
		t.Error("audit generation failure did not fail closed")
	}

	if mock.InvocationCount() != 0 {
		t.Error("connector invoked despite audit generation failure")
	}

	if out.Policy != nil || out.Result != nil || out.Evidence != nil {
		t.Error("authorization material released after audit failure")
	}

	if len(out.Audit) != 0 {
		t.Error("audit emitted without a reserved identifier")
	}

	if g.calls == 0 {
		t.Error("injected generator was not exercised")
	}
}

// DEC-IMPL-006: O1-AC-06.
func TestAuditIdentifiersPreInvocationReservation(t *testing.T) {
	e := engine()
	in, mock := validFlow()

	g := &o1Generator{
		ids: []AuditEventID{
			o1ID(1), o1ID(2), o1ID(3), o1ID(4), o1ID(5),
		},
	}

	r := &o1Registry{
		used:   make(map[AuditEventID]bool),
		failAt: 3,
	}

	e.auditIDs = &AuditIDProducer{generator: g, registry: r}

	out := e.Execute(in)

	if out.Decision != PolicyDeny || out.Error == nil {
		t.Error("reservation failure did not fail closed")
	}

	if mock.InvocationCount() != 0 {
		t.Error("connector invoked despite incomplete audit reservation")
	}

	if out.Policy != nil || out.Result != nil || out.Evidence != nil {
		t.Error("authorization material released")
	}

	if len(out.Audit) != 1 {
		t.Errorf("audit events=%d, want 1", len(out.Audit))
	} else if out.Audit[0].AuditEventID != o1ID(1) {
		t.Error("previously reserved rejection identifier not used")
	}

	if r.calls != 3 {
		t.Errorf("registry calls=%d, want 3", r.calls)
	}

	if state, ok := e.Store.State(in.Context.CaseID, in.Context.RequestID); !ok || state != ReplayDenied {
		t.Errorf("replay state=%s present=%t, want DENIED", state, ok)
	}
}
