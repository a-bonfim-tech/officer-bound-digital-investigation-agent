package referenceslice

import "errors"

// AuditIDGenerator supplies candidate audit event identifiers.
type AuditIDGenerator interface {
	Generate() (AuditEventID, error)
}

// AuditIDRegistry atomically reserves identifiers.
type AuditIDRegistry interface {
	Reserve(id AuditEventID) (bool, error)
}

// AuditIDProducer coordinates identifier generation and reservation.
type AuditIDProducer struct {
	generator AuditIDGenerator
	registry  AuditIDRegistry
}

// ReserveIDs is a temporary RED-phase scaffold.
// Functional implementation is intentionally deferred.
func (p *AuditIDProducer) ReserveIDs(count int) ([]AuditEventID, error) {
	return nil, errors.New("audit identifier producer not implemented")
}
