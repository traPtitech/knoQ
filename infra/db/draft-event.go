package db

import (
	"context"

	"github.com/gofrs/uuid"
	"github.com/traPtitech/knoQ/domain"
	"github.com/traPtitech/knoQ/domain/filters"
	"gorm.io/gorm"
)

func draftEventFullPreload(tx *gorm.DB) *gorm.DB {
	return tx.Preload("Group").Preload("Group.Members").Preload("Group.Admins").Preload("Group.CreatedBy").
		Preload("Room").Preload("Room.Events").Preload("Room.Admins").Preload("Room.CreatedBy").
		Preload("Admins").Preload("Admins.User").
		Preload("Tags").Preload("Tags.Tag").
		Preload("Attendees").Preload("Attendees.User").
		Preload("CreatedBy")
}

func (repo *gormRepository) CreateDraftEvent(context.Context, domain.UpsertDraftEventArgs) (*domain.DraftEvent, error) {
	return nil, nil
}

func (repo *gormRepository) UpdateDraftEvent(ctx context.Context, draftEventID uuid.UUID, args domain.UpsertDraftEventArgs) (*domain.DraftEvent, error) {
	return nil, nil
}

func (repo *gormRepository) DeleteDraftEvent(ctx context.Context, draftEventID uuid.UUID) error {
	return nil
}

func (repo *gormRepository) UpsertDraftEventSchedule(ctx context.Context, draftEventID uuid.UUID, userID uuid.UUID, scheduleStatus []domain.WriteTimeWindowAvailability) error {
	return nil
}

func (repo *gormRepository) GetDraftEvent(ctx context.Context, draftEventID uuid.UUID) (*domain.DraftEvent, error) {
	e, err := getDraftEvent(draftEventFullPreload(getTx(ctx, repo.db.WithContext(ctx))), draftEventID)
	if err != nil {
		return nil, defaultErrorHandling(err)
	}
	dde := convDraftEventTodomainDraftEvent(*e)
	return &dde, defaultErrorHandling(err)
}

func (repo *gormRepository) GetAllDraftEvents(ctx context.Context, expr filters.Expr) ([]*domain.DraftEvent, error) {
	return []*domain.DraftEvent{}, nil
}

func (repo *gormRepository) AddDraftEventTag(ctx context.Context, draftEventID uuid.UUID, params domain.DraftEventTagParams) error {
	return nil
}

func (repo *gormRepository) DeleteDraftEventTag(ctx context.Context, requesterID uuid.UUID, draftEventID uuid.UUID, tagName string) error {
	return nil
}

func getDraftEvent(db *gorm.DB, draftEventID uuid.UUID) (*DraftEvent, error) {
	draftEvent := DraftEvent{}
	err := db.Take(&draftEvent, draftEventID).Error
	return &draftEvent, err
}

/*
func getDraftEvents(db *gorm.DB, query string, args []interface{}) ([]*DraftEvent, error) {
	draftEvents := make([]*DraftEvent, 0)
	err := db.Where(query, args...).Group("id").Order("time_start").Find(&draftEvents).Error
	return draftEvents, err
}
*/
