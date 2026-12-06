package promotions

import (
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestVisiblePromotionsQueryFiltersExpiredAndSortsNewestFirst(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost user=test dbname=test sslmode=disable"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	if err != nil {
		t.Fatalf("open dry-run database: %v", err)
	}

	cutoff := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	var result []Promotion
	query := visiblePromotionsQuery(db, cutoff).Find(&result)
	if query.Error != nil {
		t.Fatalf("build visible promotions query: %v", query.Error)
	}

	sql := query.Statement.SQL.String()
	if !strings.Contains(sql, `ends_at >= $1`) {
		t.Errorf("query %q does not filter out expired promotions", sql)
	}
	if !strings.Contains(sql, `ORDER BY starts_at ASC`) {
		t.Errorf("query %q is not ordered by oldest start date first", sql)
	}
	if len(query.Statement.Vars) != 1 {
		t.Errorf("query variables = %#v, want cutoff %s", query.Statement.Vars, cutoff)
	} else if variable, ok := query.Statement.Vars[0].(time.Time); !ok || !variable.Equal(cutoff) {
		t.Errorf("query cutoff variable = %#v, want %s", query.Statement.Vars[0], cutoff)
	}
}
