package domain_test

import (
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
	pc := domain.NewPointCard(domain.VisitorID(1), 7)

	if pc.VisitorID != domain.VisitorID(1) {
		t.Errorf("VisitorID = %v, want %v", pc.VisitorID, domain.VisitorID(1))
	}
	if pc.StampCount != 7 {
		t.Errorf("StampCount = %v, want %v", pc.StampCount, 7)
	}
	if pc.Status() != domain.StatusSupporter {
		t.Errorf("Status() = %v, want %v", pc.Status(), domain.StatusSupporter)
	}
}
