package referenceslice

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
)

const auditIDMaxAttempts = 8

// AuditIDGenerator supplies candidate audit event identifiers.
// Implementations shared across goroutines must be concurrency-safe.
type AuditIDGenerator interface {
	Generate() (AuditEventID, error)
}

// AuditIDRegistry atomically reserves identifiers.
// A false result without an error indicates a collision.
type AuditIDRegistry interface {
	Reserve(id AuditEventID) (bool, error)
}

// CryptoAuditIDGenerator generates identifiers using 128 random bits.
type CryptoAuditIDGenerator struct{}

func (CryptoAuditIDGenerator) Generate() (AuditEventID, error) {
	var entropy [16]byte

	if _, err := rand.Read(entropy[:]); err != nil {
		return "", fmt.Errorf("audit entropy failure: %w", err)
	}

	return AuditEventID(
		"evt_" + hex.EncodeToString(entropy[:]),
	), nil
}

// memoryAuditIDRegistry retains reservations for the process lifetime.
// It does not provide persistent or cross-process uniqueness.
type memoryAuditIDRegistry struct {
	mu   sync.Mutex
	used map[AuditEventID]struct{}
}

func (r *memoryAuditIDRegistry) Reserve(
	id AuditEventID,
) (bool, error) {
	if failure := ValidateAuditEventID(id); failure != nil {
		return false, errors.New("invalid audit identifier")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.used == nil {
		r.used = make(map[AuditEventID]struct{})
	}

	if _, exists := r.used[id]; exists {
		return false, nil
	}

	r.used[id] = struct{}{}

	return true, nil
}

// AuditIDProducer coordinates identifier generation and reservation.
type AuditIDProducer struct {
	generator AuditIDGenerator
	registry  AuditIDRegistry
}

// The default producer shares one uniqueness domain across Engine
// instances within the current process.
var defaultAuditIDProducer = &AuditIDProducer{
	generator: CryptoAuditIDGenerator{},
	registry:  &memoryAuditIDRegistry{},
}

// ReserveIDs returns a complete batch of reserved identifiers.
//
// On failure, no partial batch is returned. Identifiers already
// reserved remain unavailable for reuse.
func (p *AuditIDProducer) ReserveIDs(
	count int,
) ([]AuditEventID, error) {
	if p == nil || p.generator == nil || p.registry == nil {
		return nil, errors.New("audit identifier producer unavailable")
	}

	if count <= 0 {
		return nil, errors.New("invalid audit identifier count")
	}

	ids := make([]AuditEventID, 0, count)

	for i := 0; i < count; i++ {
		reserved := false

		for attempt := 0; attempt < auditIDMaxAttempts; attempt++ {
			id, err := p.generator.Generate()

			if err != nil {
				return nil, fmt.Errorf(
					"audit identifier generation failed: %w", err,
				)
			}

			if failure := ValidateAuditEventID(id); failure != nil {
				return nil, errors.New(
					"generator returned invalid audit identifier",
				)
			}

			ok, err := p.registry.Reserve(id)

			if err != nil {
				return nil, fmt.Errorf(
					"audit identifier reservation failed: %w", err,
				)
			}

			if !ok {
				continue
			}

			ids = append(ids, id)
			reserved = true
			break
		}

		if !reserved {
			return nil, errors.New(
				"audit identifier collision limit exhausted",
			)
		}
	}

	return ids, nil
}
