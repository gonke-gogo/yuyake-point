package domain_test

import (
	"errors"
	"testing"

	"yuyake-point/internal/pointcard/domain"
)

func TestNewStatus(t *testing.T) {
	tests := []struct {
		name       string
		stampCount int
		want       domain.Status
	}{
		{"zero", 0, domain.StatusBeginner},
		{"beginner upper bound", 2, domain.StatusBeginner},
		{"regular lower bound", 3, domain.StatusRegular},
		{"regular upper bound", 5, domain.StatusRegular},
		{"supporter lower bound", 6, domain.StatusSupporter},
		{"supporter upper bound", 9, domain.StatusSupporter},
		{"legend lower bound", 10, domain.StatusLegend},
		{"legend well above", 100, domain.StatusLegend},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.NewStatus(tt.stampCount)
			if got != tt.want {
				t.Errorf("NewStatus(%d) = %v, want %v", tt.stampCount, got, tt.want)
			}
		})
	}
}

func TestNewPointCard(t *testing.T) {
	t.Run("builds a point card with a valid visitor id and a positive stamp count", func(t *testing.T) {
		pc, err := domain.NewPointCard(domain.VisitorID(1), 7)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if pc.VisitorID() != domain.VisitorID(1) {
			t.Errorf("VisitorID() = %v, want %v", pc.VisitorID(), domain.VisitorID(1))
		}
		if pc.StampCount() != 7 {
			t.Errorf("StampCount() = %v, want %v", pc.StampCount(), 7)
		}
	})

	t.Run("allows a stamp count of zero", func(t *testing.T) {
		pc, err := domain.NewPointCard(domain.VisitorID(1), 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if pc.StampCount() != 0 {
			t.Errorf("StampCount() = %v, want %v", pc.StampCount(), 0)
		}
	})

	t.Run("rejects a zero visitor id", func(t *testing.T) {
		_, err := domain.NewPointCard(domain.VisitorID(0), 7)
		if !errors.Is(err, domain.ErrInvalidVisitorID) {
			t.Errorf("err = %v, want %v", err, domain.ErrInvalidVisitorID)
		}
	})

	t.Run("rejects a negative stamp count", func(t *testing.T) {
		_, err := domain.NewPointCard(domain.VisitorID(1), -1)
		if !errors.Is(err, domain.ErrInvalidStampCount) {
			t.Errorf("err = %v, want %v", err, domain.ErrInvalidStampCount)
		}
	})

	t.Run("derives status from the stamp count", func(t *testing.T) {
		tests := []struct {
			name       string
			stampCount int
			want       domain.Status
		}{
			{"beginner", 2, domain.StatusBeginner},
			{"regular", 3, domain.StatusRegular},
			{"supporter", 6, domain.StatusSupporter},
			{"legend", 10, domain.StatusLegend},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				pc, err := domain.NewPointCard(domain.VisitorID(1), tt.stampCount)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got := pc.Status(); got != tt.want {
					t.Errorf("Status() = %v, want %v", got, tt.want)
				}
			})
		}
	})
}
