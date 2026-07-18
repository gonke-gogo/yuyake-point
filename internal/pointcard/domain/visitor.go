package domain

type VisitorID int64

type Visitor struct {
	ID   VisitorID
	Name string
}

func NewVisitor(name string) (*Visitor, error) {
	if name == "" {
		return nil, ErrVisitorNameRequired
	}
	return &Visitor{Name: name}, nil
}
