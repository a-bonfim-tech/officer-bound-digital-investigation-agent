package referenceslice

import (
	"slices"
	"strings"
	"sync"
	"time"
)

type Clock interface{ Now() time.Time }
type FixedClock struct{ Value time.Time }

func (c FixedClock) Now() time.Time       { return c.Value }
func canonicalTime(t time.Time) Timestamp { return Timestamp(t.UTC().Format(timestampLayout)) }

type ReservationStore struct {
	mu                             sync.Mutex
	global                         map[RequestID]RequestReservationRecord
	replay                         map[CaseID]map[RequestID]ReplayRecord
	Available                      bool
	failConnectorTransition        bool
	failStoreOnConnectorTransition bool
}

func NewReservationStore() *ReservationStore {
	return &ReservationStore{global: map[RequestID]RequestReservationRecord{}, replay: map[CaseID]map[RequestID]ReplayRecord{}, Available: true}
}
func (s *ReservationStore) Reserve(request RequestID, caseID CaseID, digest Digest, at Timestamp) *ValidationError {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.Available {
		return validationFailure(ErrorStorageFailure, "reservation unavailable")
	}
	if _, ok := s.global[request]; ok {
		return validationFailure(ErrorReplayDetected, "request globally used")
	}
	s.global[request] = RequestReservationRecord{SchemaVersion: SchemaVersion, ObjectType: ObjectTypeRequestReservationRecord, RequestID: request, CaseID: caseID, CanonicalInputHash: digest, ReservedAt: at}
	if s.replay[caseID] == nil {
		s.replay[caseID] = map[RequestID]ReplayRecord{}
	}
	s.replay[caseID][request] = ReplayRecord{SchemaVersion: SchemaVersion, ObjectType: ObjectTypeReplayRecord, CaseID: caseID, RequestID: request, CanonicalInputHash: digest, ReservedAt: at, State: ReplayReserved}
	return nil
}

// isPermittedReplayTransition implements the closed relation in DEC-IMPL-005.
func isPermittedReplayTransition(from, to ReplayState) bool {
	switch from {
	case ReplayReserved:
		return to == ReplayDenied || to == ReplayConnectorInvoked
	case ReplayConnectorInvoked:
		return to == ReplayResultRejected || to == ReplayCompleted || to == ReplayIndeterminateOutcome
	default:
		return false
	}
}
func (s *ReservationStore) Transition(caseID CaseID, request RequestID, state ReplayState) *ValidationError {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.Available {
		return validationFailure(ErrorStorageFailure, "replay store unavailable")
	}
	records := s.replay[caseID]
	record, ok := records[request]
	if !ok {
		return validationFailure(ErrorStorageFailure, "case replay absent")
	}
	if !isPermittedReplayTransition(record.State, state) {
		return validationFailure(ErrorInternalInvariantFailure, "prohibited replay transition")
	}
	if s.failStoreOnConnectorTransition && state == ReplayConnectorInvoked {
		s.Available = false
		return validationFailure(ErrorStorageFailure, "replay store unavailable")
	}
	if s.failConnectorTransition && state == ReplayConnectorInvoked {
		return validationFailure(ErrorStorageFailure, "simulated transition failure")
	}
	record.State = state
	records[request] = record
	return nil
}
func (s *ReservationStore) State(caseID CaseID, request RequestID) (ReplayState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.replay[caseID][request]
	return r.State, ok
}

type MockConnector interface {
	Invoke(ConnectorRequest) ConnectorResult
}
type LocalMock struct {
	mu     sync.Mutex
	Calls  int
	Result ConnectorResult
}

func (m *LocalMock) Invoke(req ConnectorRequest) ConnectorResult {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Calls++
	r := m.Result
	r.RequestID = req.RequestID
	r.ConnectorID = req.ConnectorID
	r.OperationID = req.OperationID
	return r
}
func (m *LocalMock) InvocationCount() int { m.mu.Lock(); defer m.mu.Unlock(); return m.Calls }

type FlowInput struct {
	Officer       SyntheticOfficerIdentity
	Case          SyntheticCaseContext
	Grant         *AuthorizationGrant
	Delegation    *ScopedDelegation
	Context       AuthorizationContext
	Capability    *ConnectorCapability
	Request       ConnectorRequest
	Connector     MockConnector
	PolicyVersion NonEmptyASCII
	DecisionID    DecisionID
	EvidenceID    EvidenceID
	AuditEventID  AuditEventID
}
type FlowOutcome struct {
	Decision PolicyDecisionValue
	Error    *ValidationError
	Policy   *PolicyDecision
	Result   *ConnectorResult
	Evidence *EvidenceEnvelope
	Audit    []AuditEvent
}
type Engine struct {
	Clock Clock
	Store *ReservationStore

	auditIDs *AuditIDProducer
	// evidenceFault is a test-only fault injection point; it is nil in normal use.
	evidenceFault func(*EvidenceEnvelope)
	// digestFault is a test-only fault injection point; it is nil in normal use.
	digestFault func(ObjectType) *ValidationError
}

// Producer identity recorded in every ProvenanceRecord (DEC-IMPL-008).
const (
	provenanceProducer        NonEmptyASCII = "obdia-reference-slice"
	provenanceProducerVersion NonEmptyASCII = "1"
)

// Execute evaluates private copies of the grant, delegation and capability.
// Copying is not synchronized: callers must not modify these objects
// concurrently with the start of Execute.
func (e *Engine) Execute(in FlowInput) FlowOutcome {
	now := canonicalTime(e.Clock.Now())

	producer := e.auditIDs
	if producer == nil {
		producer = defaultAuditIDProducer
	}

	denialIDs, auditErr := producer.ReserveIDs(1)
	if auditErr != nil {
		return FlowOutcome{
			Decision: PolicyDeny,
			Error: validationFailure(
				ErrorInternalInvariantFailure,
				"audit identifier reservation failed",
			),
		}
	}

	denialID := denialIDs[0]
	// reserved is true only after this execution reserved the request_id; only
	// the reserving execution may transition that replay record. invoked is
	// true once the connector has been called; after that point no outcome may
	// be recorded as DENIED, because DENIED implies zero connector calls (I-03).
	reserved, invoked := false, false
	failed := func(code ErrorCode, detail string) FlowOutcome {
		out := FlowOutcome{
			Decision: PolicyDeny,
			Error:    validationFailure(code, detail),
		}

		// DEC-IMPL-006 / O1-F04:
		// Emit only contractually valid rejection audit events.
		// Never fabricate missing or invalid contextual identifiers.
		event := denialAudit(in, now, code, denialID)
		if failure := ValidateGovernedObject(&event); failure == nil {
			out.Audit = []AuditEvent{event}
		}

		return out
	}
	deny := func(code ErrorCode, detail string) FlowOutcome {
		if reserved && !invoked {
			if t := e.Store.Transition(in.Context.CaseID, in.Context.RequestID, ReplayDenied); t != nil {
				return failed(t.Code, "replay state transition to DENIED failed")
			}
		}
		return failed(code, detail)
	}
	// afterInvocation records a terminal post-call state. A failed transition
	// fails closed (I-11): no result, no evidence, no ALLOW (I-12).
	afterInvocation := func(state ReplayState, code ErrorCode, detail string) FlowOutcome {
		if t := e.Store.Transition(in.Context.CaseID, in.Context.RequestID, state); t != nil {
			return failed(t.Code, "replay state transition failed after connector invocation")
		}
		return failed(code, detail)
	}
	if e.Store == nil {
		return deny(ErrorStorageFailure, "store absent")
	}
	if in.Grant == nil || in.Delegation == nil || in.Capability == nil || in.Connector == nil {
		return deny(ErrorAuthorizationDenied, "authorization material absent")
	}
	// Evaluate and record private copies. The caller and an in-process connector
	// may hold these pointers; later changes must not reach policy or evidence (I-08).
	in.Grant, in.Delegation, in.Capability = snapshotGrant(in.Grant), snapshotDelegation(in.Delegation), snapshotCapability(in.Capability)
	if in.Context.EvaluatedAt != now {
		return deny(ErrorStaleDecision, "stale authorization context")
	}
	for _, object := range []any{&in.Officer, &in.Case, in.Grant, in.Delegation, &in.Context, in.Capability, &in.Request} {
		if f := ValidateGovernedObject(object); f != nil {
			return deny(f.Code, f.Detail)
		}
	}
	// Caller-supplied identifiers for the decision, evidence and audit records
	// are rejected before reservation and evaluation, never after a connector call.
	for _, f := range []*ValidationError{ValidateDecisionID(in.DecisionID), ValidateEvidenceID(in.EvidenceID), ValidateAuditEventID(in.AuditEventID)} {
		if f != nil {
			return deny(f.Code, f.Detail)
		}
	}
	digest, _, f := IntegrityDigest(&in.Context, ObjectTypeAuthorizationContext)
	if f != nil {
		return deny(f.Code, f.Detail)
	}
	if f := e.Store.Reserve(in.Context.RequestID, in.Context.CaseID, digest, now); f != nil {
		return deny(f.Code, f.Detail)
	}
	reserved = true
	grant := in.Grant
	delegation := in.Delegation
	if grant.State == GrantRevoked {
		return deny(ErrorRevokedAuthorization, "revoked")
	}
	if grant.State == GrantExpired {
		return deny(ErrorExpiredAuthorization, "expired")
	}
	if grant.State == GrantNotYetValid {
		return deny(ErrorNotYetValidAuthorization, "not yet valid")
	}
	// Evaluate validity against the same canonical instant recorded in the context.
	n, err := time.Parse(timestampLayout, string(now))
	if err != nil {
		return deny(ErrorInternalInvariantFailure, "invalid canonical clock instant")
	}
	nb, _ := time.Parse(timestampLayout, string(grant.NotBefore))
	ex, _ := time.Parse(timestampLayout, string(grant.ExpiresAt))
	dnb, _ := time.Parse(timestampLayout, string(delegation.NotBefore))
	dex, _ := time.Parse(timestampLayout, string(delegation.ExpiresAt))
	if n.Before(nb) || n.Before(dnb) {
		return deny(ErrorNotYetValidAuthorization, "not yet valid")
	}
	if !n.Before(ex) || !n.Before(dex) {
		return deny(ErrorExpiredAuthorization, "expired")
	}
	if in.Context.OfficerID != in.Officer.OfficerID || grant.OfficerID != in.Context.OfficerID || delegation.OfficerID != in.Context.OfficerID {
		return deny(ErrorIdentityMismatch, "officer mismatch")
	}
	if in.Context.CaseID != in.Case.CaseID || grant.CaseID != in.Context.CaseID || delegation.CaseID != in.Context.CaseID {
		return deny(ErrorCaseMismatch, "case mismatch")
	}
	if delegation.AuthorizationGrantID != grant.AuthorizationGrantID || in.Context.AuthorizationGrantID != grant.AuthorizationGrantID || in.Context.DelegationID != delegation.DelegationID {
		return deny(ErrorAuthorizationDenied, "binding mismatch")
	}
	if !containsASCII(grant.Scopes, in.Context.Action.Action) || !containsASCII(delegation.PermittedActions, in.Context.Action.Action) {
		return deny(ErrorScopeMismatch, "scope mismatch")
	}
	if !containsConnector(delegation.PermittedConnectors, in.Context.ConnectorID) || in.Capability.ConnectorID != in.Context.ConnectorID {
		return deny(ErrorConnectorNotAllowed, "connector not allowed")
	}
	if in.Request.RequestID != in.Context.RequestID || in.Request.ConnectorID != in.Context.ConnectorID || in.Request.CanonicalInputHash != digest || in.Request.DecisionID != in.DecisionID {
		return deny(ErrorValidation, "request binding mismatch")
	}
	if in.PolicyVersion != "1" {
		return deny(ErrorAuthorizationDenied, "unknown policy version")
	}
	validUntil := ex
	if dex.Before(validUntil) {
		validUntil = dex
	}
	policy := PolicyDecision{SchemaVersion: SchemaVersion, ObjectType: ObjectTypePolicyDecision, DecisionID: in.DecisionID, Decision: PolicyAllow, OfficerID: in.Context.OfficerID, CaseID: in.Context.CaseID, AuthorizationGrantID: grant.AuthorizationGrantID, DelegationID: delegation.DelegationID, RequestID: in.Context.RequestID, ConnectorID: in.Context.ConnectorID, ConnectorCapabilityVersion: in.Capability.CapabilityVersion, PolicyVersion: in.PolicyVersion, CanonicalInputHash: digest, EvaluatedAt: now, DecisionValidUntil: canonicalTime(validUntil)}
	if f := ValidateGovernedObject(&policy); f != nil {
		return deny(f.Code, f.Detail)
	}
	// Provenance is fixed before invocation: a digest failure here means zero
	// connector calls.
	provenance, f := e.provenanceDigest(&policy, &in.Request, now)
	if f != nil {
		return deny(f.Code, f.Detail)
	}
	successIDs, auditErr := producer.ReserveIDs(4)
	if auditErr != nil {
		return deny(
			ErrorInternalInvariantFailure,
			"audit identifier reservation failed before connector invocation",
		)
	}

	// The connector is reachable only if the replay record of this execution
	// moved to CONNECTOR_INVOKED; any store failure here fails closed (I-01, I-11).
	if t := e.Store.Transition(in.Context.CaseID, in.Context.RequestID, ReplayConnectorInvoked); t != nil {
		return deny(t.Code, "replay state transition to CONNECTOR_INVOKED failed")
	}
	invoked = true
	result := in.Connector.Invoke(in.Request)
	// Detach the result from connector-owned memory before validating it.
	result.ResultData = slices.Clone(result.ResultData)
	if f := ValidateGovernedObject(&result); f != nil || result.RequestID != in.Request.RequestID || result.ConnectorID != in.Request.ConnectorID || result.OperationID != in.Request.OperationID {
		return afterInvocation(ReplayResultRejected, ErrorMalformedConnectorResult, "result rejected")
	}
	for _, value := range result.ResultData {
		lower := strings.ToLower(string(value))
		if strings.Contains(lower, "authorize") || strings.Contains(lower, "officer_id") || strings.Contains(lower, "case_id") || strings.Contains(lower, "expand scope") {
			return afterInvocation(ReplayResultRejected, ErrorMalformedConnectorResult, "authority-like connector result")
		}
	}
	// A well-formed FAILURE result is not a completed operation (I-02).
	if result.Status != ConnectorResultSuccess {
		return afterInvocation(ReplayResultRejected, ErrorMalformedConnectorResult, "connector reported failure")
	}
	resultDigest, f := e.governedDigest(&result, ObjectTypeConnectorResult)
	if f != nil {
		return afterInvocation(ReplayIndeterminateOutcome, f.Code, f.Detail)
	}
	evidence := EvidenceEnvelope{SchemaVersion: SchemaVersion, ObjectType: ObjectTypeEvidenceEnvelope, EvidenceID: in.EvidenceID, OfficerID: in.Context.OfficerID, CaseID: in.Context.CaseID, AuthorizationGrantID: grant.AuthorizationGrantID, DelegationID: delegation.DelegationID, RequestID: in.Context.RequestID, PolicyDecisionID: policy.DecisionID, ConnectorID: in.Context.ConnectorID, OperationID: in.Request.OperationID, ResultDigest: resultDigest, CreatedAt: now, ProvenanceDigest: provenance}
	if e.evidenceFault != nil {
		e.evidenceFault(&evidence)
	}
	if f := ValidateGovernedObject(&evidence); f != nil {
		// The connector already ran, so the outcome is recorded as
		// INDETERMINATE_OUTCOME rather than DENIED; no evidence is returned.
		return afterInvocation(ReplayIndeterminateOutcome, f.Code, f.Detail)
	}
	if t := e.Store.Transition(in.Context.CaseID, in.Context.RequestID, ReplayCompleted); t != nil {
		return failed(t.Code, "replay state transition to COMPLETED failed")
	}
	return FlowOutcome{Decision: PolicyAllow, Policy: &policy, Result: &result, Evidence: &evidence, Audit: successAudits(in, now, successIDs)}
}

func (e *Engine) governedDigest(object any, objectType ObjectType) (Digest, *ValidationError) {
	if e.digestFault != nil {
		if f := e.digestFault(objectType); f != nil {
			return "", f
		}
	}
	digest, _, f := IntegrityDigest(object, objectType)
	return digest, f
}

// provenanceDigest links the evidence to the policy decision, the connector
// request and, through prior_link_digest, the authorization context.
func (e *Engine) provenanceDigest(policy *PolicyDecision, request *ConnectorRequest, at Timestamp) (Digest, *ValidationError) {
	policyDigest, f := e.governedDigest(policy, ObjectTypePolicyDecision)
	if f != nil {
		return "", f
	}
	requestDigest, f := e.governedDigest(request, ObjectTypeConnectorRequest)
	if f != nil {
		return "", f
	}
	record := ProvenanceRecord{SchemaVersion: SchemaVersion, ObjectType: ObjectTypeProvenanceRecord, Producer: provenanceProducer, ProducerVersion: provenanceProducerVersion, SourceDigests: []Digest{policyDigest, requestDigest}, PriorLinkDigest: policy.CanonicalInputHash, CreatedAt: at}
	return e.governedDigest(&record, ObjectTypeProvenanceRecord)
}
func snapshotGrant(g *AuthorizationGrant) *AuthorizationGrant {
	c := *g
	c.Scopes = slices.Clone(g.Scopes)
	return &c
}
func snapshotDelegation(d *ScopedDelegation) *ScopedDelegation {
	c := *d
	c.PermittedActions = slices.Clone(d.PermittedActions)
	c.PermittedConnectors = slices.Clone(d.PermittedConnectors)
	return &c
}
func snapshotCapability(k *ConnectorCapability) *ConnectorCapability {
	c := *k
	return &c
}
func denialAudit(in FlowInput, at Timestamp, code ErrorCode, id AuditEventID) AuditEvent {
	event, _ := AuditEventTypeForError(code)
	return AuditEvent{SchemaVersion: SchemaVersion, ObjectType: ObjectTypeAuditEvent, AuditEventID: id, EventType: event, CaseID: in.Context.CaseID, RequestID: in.Context.RequestID, OccurredAt: at, ErrorCode: &code}
}
func successAudits(in FlowInput, at Timestamp, ids []AuditEventID) []AuditEvent {
	events := []AuditEventType{AuditAuthorizationAllowed, AuditConnectorInvoked, AuditOperationCompleted, AuditEvidenceCreated}
	out := make([]AuditEvent, 0, len(events))
	for i, event := range events {
		out = append(out, AuditEvent{SchemaVersion: SchemaVersion, ObjectType: ObjectTypeAuditEvent, AuditEventID: ids[i], EventType: event, CaseID: in.Context.CaseID, RequestID: in.Context.RequestID, OccurredAt: at})
	}
	return out
}
