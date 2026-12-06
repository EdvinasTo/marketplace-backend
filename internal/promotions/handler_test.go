package promotions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type stubPromotionRepository struct {
	items []Promotion
	err   error
}

func (s stubPromotionRepository) FindVisible(context.Context, time.Time) ([]Promotion, error) {
	return s.items, s.err
}

func (s stubPromotionRepository) FindByID(context.Context, uuid.UUID) (Promotion, error) {
	return Promotion{}, s.err
}

func testPromotion(title string, startsAt, endsAt time.Time) Promotion {
	discount := 15.0

	return Promotion{
		ID:          uuid.New(),
		Title:       title,
		Subtitle:    "A limited-time offer",
		Description: "Promotion details",
		ImageURL:    "https://example.com/promotion.jpg",
		Discount:    &discount,
		ButtonText:  "Shop now",
		ButtonURL:   "retro-games",
		StartsAt:    startsAt,
		EndsAt:      endsAt,
	}
}

func TestListPromotionsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		items      []Promotion
		err        error
		wantStatus int
		wantCount  int
	}{
		{
			name: "successfully returns promotions",
			items: []Promotion{
				testPromotion("Current", now.Add(-24*time.Hour), now.Add(24*time.Hour)),
				testPromotion("Upcoming", now.Add(48*time.Hour), now.Add(72*time.Hour)),
			},
			wantStatus: http.StatusOK,
			wantCount:  2,
		},
		{
			name:       "returns empty array when no promotions exist",
			items:      []Promotion{},
			wantStatus: http.StatusOK,
			wantCount:  0,
		},
		{
			name:       "returns internal server error when repository fails",
			err:        errors.New("database unavailable"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewService(stubPromotionRepository{
				items: test.items,
				err:   test.err,
			})

			service.now = func() time.Time {
				return now
			}

			handler := NewHandler(service)

			router := gin.New()
			router.GET("/api/v1/promotions", handler.List)

			response := httptest.NewRecorder()
			request := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/promotions",
				nil,
			)

			router.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf(
					"status = %d, want %d; body=%q",
					response.Code,
					test.wantStatus,
					response.Body.String(),
				)
			}

			if test.wantStatus != http.StatusOK {
				return
			}

			var result []Promotion

			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
				t.Fatalf("decode promotions: %v", err)
			}

			if len(result) != test.wantCount {
				t.Fatalf(
					"promotion count = %d, want %d",
					len(result),
					test.wantCount,
				)
			}

			if result == nil {
				t.Fatal("expected JSON array, got null")
			}
			if test.wantCount > 0 {
				var fields []map[string]json.RawMessage
				if err := json.Unmarshal(response.Body.Bytes(), &fields); err != nil {
					t.Fatalf("decode response fields: %v", err)
				}
				for _, excluded := range []string{"startsAt", "endsAt", "createdAt"} {
					if _, ok := fields[0][excluded]; ok {
						t.Errorf("response unexpectedly includes %q", excluded)
					}
				}
				if !strings.Contains(response.Body.String(), "title") {
					t.Error("response is missing promotion fields")
				}
			}
		})
	}
}
