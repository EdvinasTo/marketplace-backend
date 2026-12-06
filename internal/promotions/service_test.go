package promotions

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type servicePromotionRepository struct {
	items []Promotion
	err   error
	at    time.Time
}

func (r *servicePromotionRepository) FindVisible(_ context.Context, at time.Time) ([]Promotion, error) {
	r.at = at
	return r.items, r.err
}

func (r *servicePromotionRepository) FindByID(context.Context, uuid.UUID) (Promotion, error) {
	return Promotion{}, r.err
}

func TestServiceListVisiblePassesCurrentTimeAndReturnsPromotions(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

	items := []Promotion{
		{
			ID:       uuid.New(),
			Title:    "Active promotion",
			StartsAt: now.Add(-24 * time.Hour),
			EndsAt:   now.Add(time.Hour),
		},
		{
			ID:       uuid.New(),
			Title:    "Upcoming promotion",
			StartsAt: now.Add(time.Hour),
			EndsAt:   now.Add(48 * time.Hour),
		},
	}

	repository := &servicePromotionRepository{items: items}
	service := NewService(repository)
	service.now = func() time.Time {
		return now
	}

	result, err := service.ListVisible(context.Background())
	if err != nil {
		t.Fatalf("ListVisible() error = %v", err)
	}

	if !repository.at.Equal(now) {
		t.Fatalf("repository cutoff = %s, want %s", repository.at, now)
	}

	if len(result) != len(items) {
		t.Fatalf("promotion count = %d, want %d", len(result), len(items))
	}

	for i := range items {
		if result[i].ID != items[i].ID {
			t.Errorf("promotion[%d] ID = %v, want %v", i, result[i].ID, items[i].ID)
		}
	}
}

func TestServiceListVisibleReturnsEmptySlice(t *testing.T) {
	service := NewService(&servicePromotionRepository{items: []Promotion{}})
	result, err := service.ListVisible(context.Background())
	if err != nil {
		t.Fatalf("ListVisible() error = %v", err)
	}
	if result == nil || len(result) != 0 {
		t.Fatalf("ListVisible() = %#v, want non-nil empty slice", result)
	}
}

func TestServiceListVisibleWrapsRepositoryError(t *testing.T) {
	wantErr := errors.New("database unavailable")
	service := NewService(&servicePromotionRepository{err: wantErr})
	_, err := service.ListVisible(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("ListVisible() error = %v, want wrapped %v", err, wantErr)
	}
}
