package referenceslice

import (
	"testing"
	"time"
)

type sequenceClock struct {
	first, second time.Time
	calls         int
}

func (c *sequenceClock) Now() time.Time {
	c.calls++
	if c.calls == 1 {
		return c.first
	}
	return c.second
}

func TestSingleInstantTimeEvaluation(t *testing.T) {
	tests := []struct {
		name, first, second string
		delegationOnly      bool
		want                PolicyDecisionValue
		code                ErrorCode
	}{
		{"backward_at_expiry", "11:00:00.000", "10:59:59.999", false, PolicyDeny, ErrorExpiredAuthorization},
		{"forward_across_expiry", "10:59:59.999", "11:00:00.000", false, PolicyAllow, ""},
		{"submillisecond", "10:59:59.9995", "10:59:59.9995", false, PolicyAllow, ""},
		{"delegation_expiry", "11:00:00.000", "10:59:59.999", true, PolicyDeny, ErrorExpiredAuthorization},
		{"delegation_not_before", "09:59:59.999", "10:00:00.000", true, PolicyDeny, ErrorNotYetValidAuthorization},
		{"delegation_at_not_before", "10:00:00.000", "09:59:59.999", true, PolicyAllow, ""},
	}
	parse := func(t *testing.T, value string) time.Time {
		t.Helper()
		v, err := time.Parse(time.RFC3339Nano, "2026-08-12T"+value+"Z")
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in, mock := validFlow()
			clock := &sequenceClock{first: parse(t, tt.first), second: parse(t, tt.second)}
			if tt.delegationOnly {
				in.Grant.ExpiresAt = ts("2026-08-12T12:00:00.000Z")
				in.Delegation.NotBefore = ts("2026-08-12T10:00:00.000Z")
			}
			at := Timestamp(clock.first.UTC().Format("2006-01-02T15:04:05.000Z"))
			in.Context.EvaluatedAt = at
			digest, _, failure := IntegrityDigest(&in.Context, ObjectTypeAuthorizationContext)
			if failure != nil {
				t.Fatal(failure)
			}
			in.Request.CanonicalInputHash = digest
			out := (&Engine{Clock: clock, Store: NewReservationStore()}).Execute(in)
			if clock.calls != 1 {
				t.Errorf("clock reads = %d, want 1", clock.calls)
			}
			if out.Decision != tt.want {
				t.Errorf("decision = %s, want %s; error = %v", out.Decision, tt.want, out.Error)
			}
			if tt.want == PolicyDeny {
				if out.Error == nil || out.Error.Code != tt.code || mock.InvocationCount() != 0 || out.Evidence != nil || out.Result != nil {
					t.Errorf("invalid denial: error=%v calls=%d", out.Error, mock.InvocationCount())
				}
			} else {
				if out.Error != nil || out.Policy == nil || out.Evidence == nil || mock.InvocationCount() != 1 {
					t.Fatal("expected successful flow")
				}
				if out.Policy.EvaluatedAt != at || out.Evidence.CreatedAt != at {
					t.Error("decision or evidence timestamp differs from canonical instant")
				}
			}
			if len(out.Audit) == 0 {
				t.Fatal("audit absent")
			}
			for _, event := range out.Audit {
				if event.OccurredAt != at {
					t.Error("audit timestamp differs from canonical instant")
				}
			}
		})
	}
}
