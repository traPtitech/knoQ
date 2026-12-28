package domain

import (
	"context"
	"time"

	"github.com/gofrs/uuid"
	"github.com/traPtitech/knoQ/domain/filters"
)

type DraftEventEditability int

const (
	EventEditable DraftEventEditability = iota
	EventUneditable
)

type TimeWindowUserStatus int

const (
	TimeWindowAvailable TimeWindowUserStatus = iota
	TimeWindowUnavailable
)

type DraftEvent struct {
	ID               uuid.UUID
	Name             string
	Description      string
	Deadline         time.Time
	Editability      DraftEventEditability
	Admins           []User
	Tags             []DraftEventTag
	Invitees         []User
	Open             bool
	TimeWindowStatus []TimeWindowInviteeStatus
	CreatedBy        User
	UserComments     []UserComment
	Model
}

type DraftEventTag struct {
	Tag    Tag
	Locked bool
}

type UserComment struct {
	UserID      uuid.UUID
	CommentedAt time.Time
	Comment     string
}

type TimeWindowInviteeStatus struct {
	TimeWindowID  uuid.UUID
	TimeStart     time.Time
	TimeEnd       time.Time
	UserResponses []TimeWindowUserResponse
}

type TimeWindowUserResponse struct {
	UserID                 uuid.UUID
	TimeWindowAvailability TimeWindowUserStatus
}

type WriteDraftEventParams struct {
	Name        string
	Description string
	Open        bool
	Deadline    time.Time
	Admins      []uuid.UUID
	Invitees    []uuid.UUID
	Tags        []EventTagParams
	TimeWindows []DraftEventTimeWindow
}

func (e *WriteDraftEventParams) TimeConsistency() bool {
	for _, tw := range e.TimeWindows {
		if !tw.TimeStart.Before(tw.TimeEnd) {
			return false
		}
	}
	return true
}

type DraftEventTagParams struct {
	Name   string
	Locked bool
}

type DraftEventTimeWindow struct {
	TimeWindowID uuid.UUID
	TimeStart    time.Time
	TimeEnd      time.Time
}

type DraftEventService interface {
	CreateDraftEvent(ctx context.Context, requesterID uuid.UUID, draftEventParams WriteDraftEventParams) (*DraftEvent, error)
	UpdateDraftEvent(ctx context.Context, requesterID uuid.UUID, draftEventID uuid.UUID, draftEventParams WriteDraftEventParams) (*DraftEvent, error)
	DeleteDraftEvent(ctx context.Context, requesterID uuid.UUID, draftEventID uuid.UUID) error

	AddDraftEventTag(ctx context.Context, requesterID uuid.UUID, draftEventID uuid.UUID, tagName string, locked bool) error
	DeleteDraftEventTag(ctx context.Context, requesterID uuid.UUID, draftEventID uuid.UUID, tagName string) error

	GetDraftEvent(ctx context.Context, draftEventID uuid.UUID) (*DraftEvent, error)
	GetDraftEvents(ctx context.Context, requesterID uuid.UUID, expr filters.Expr) ([]*DraftEvent, error)

	UpsertMeDraftEventAvailability(ctx context.Context, requesterID uuid.UUID, draftEventID uuid.UUID, schedule []WriteTimeWindowAvailability) error

	IsDraftEventAdmins(ctx context.Context, requesterID uuid.UUID, draftEventID uuid.UUID) bool
}

type WriteTimeWindowAvailability struct {
	TimeWindowID uuid.UUID
	Status       ScheduleStatus
}

type UpsertDraftEventArgs struct {
	WriteDraftEventParams
	CreatedBy uuid.UUID
}

type DraftEventRepository interface {
	CreateDraftEvent(ctx context.Context, args UpsertDraftEventArgs) (*DraftEvent, error)

	UpdateDraftEvent(ctx context.Context, draftEventID uuid.UUID, args UpsertDraftEventArgs) (*DraftEvent, error)

	DeleteDraftEvent(ctx context.Context, draftEventID uuid.UUID) error

	AddDraftEventTag(ctx context.Context, draftEventID uuid.UUID, params DraftEventTagParams) error

	DeleteDraftEventTag(ctx context.Context, draftEventID uuid.UUID, tagName string, deleteLocked bool) error

	UpsertDraftEventSchedule(ctx context.Context, draftEventID uuid.UUID, userID uuid.UUID, scheduleStatus []WriteTimeWindowAvailability) error

	GetDraftEvent(ctx context.Context, draftEventID uuid.UUID) (*DraftEvent, error)

	GetAllDraftEvents(ctx context.Context, expr filters.Expr) ([]*DraftEvent, error)
}
