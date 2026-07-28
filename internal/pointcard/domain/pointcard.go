package domain

type Status string

const (
	StatusBeginner  Status = "beginner"  // 0-2 stamps
	StatusRegular   Status = "regular"   // 3-5 stamps
	StatusSupporter Status = "supporter" // 6-9 stamps
	StatusLegend    Status = "legend"    // 10+ stamps
)

func NewStatus(stampCount int) Status {
	switch {
	case stampCount >= 10:
		return StatusLegend
	case stampCount >= 6:
		return StatusSupporter
	case stampCount >= 3:
		return StatusRegular
	default:
		return StatusBeginner
	}
}

// PointCard is not persisted as its own table; it is assembled from the
// stamp count aggregated by StampRepository.CountByVisitor.
type PointCard struct {
	visitorID  VisitorID
	stampCount int
}

func NewPointCard(visitorID VisitorID, stampCount int) (PointCard, error) {
	if visitorID == 0 {
		return PointCard{}, ErrInvalidVisitorID
	}
	if stampCount < 0 {
		return PointCard{}, ErrInvalidStampCount
	}
	return PointCard{
		visitorID:  visitorID,
		stampCount: stampCount,
	}, nil
}

func (p PointCard) VisitorID() VisitorID {
	return p.visitorID
}

func (p PointCard) StampCount() int {
	return p.stampCount
}

func (p PointCard) Status() Status {
	return NewStatus(p.stampCount)
}
