package application

type Status string

const (
	Submitted Status = "submitted"
	OnWork    Status = "on_work"
	Approved  Status = "approved"
	Rejected  Status = "rejected"
)

func (s Status) Valid() bool {
	_, ok := s.stage()
	return ok
}

func (s Status) CanTransitionTo(next Status) bool {
	currentStage, okCurrent := s.stage()
	nextStage, okNext := next.stage()
	return okCurrent && okNext && nextStage > currentStage
}

func (s Status) stage() (int, bool) {
	switch s {
	case Submitted:
		return 0, true
	case OnWork:
		return 1, true
	case Approved, Rejected:
		return 2, true
	default:
		return 0, false
	}
}
