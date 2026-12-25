package shared

import "time"

type ChangeType string

const (
	ChangeCreated   ChangeType = "created"
	ChangeUpdated   ChangeType = "updated"
	ChangeCancelled ChangeType = "cancelled"
	ChangeDeleted   ChangeType = "deleted"
)

type EventChange struct {
	Type       ChangeType
	EventID    string
	Event      any
	OccurredAt time.Time
}

func (c ChangeType) Valid() bool {
	switch c {
	case ChangeCreated, ChangeUpdated, ChangeCancelled, ChangeDeleted:
		return true
	}
	return false
}
