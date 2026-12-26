package model

import (
	"fmt"
	"time"

	domainerrors "spbu_proj/internal/domain/errors"
)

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

type Fields struct {
	Title, Summary string
}

type Changes struct {
	Title, Summary *string
}

type Application struct {
	ID int64
	Fields
	Department   string
	Status       Status
	Date         time.Time
	Documents    []Document
	Achievements []Achievement
}

func (a Application) ValidateAchievements() error {
	if len(a.Achievements) == 0 {
		return domainerrors.ErrNoAchievements
	}
	for i, achievement := range a.Achievements {
		if err := achievement.Validate(); err != nil {
			return fmt.Errorf("достижение №%d: %w", i+1, err)
		}
	}
	return nil
}

type Document struct {
	ID                     int64
	Key, Name, ContentType string
	Size                   int64
}

type StoryStep struct {
	Date        *time.Time
	Label, Note string
	Done        bool
}

func (a Application) Story() []StoryStep {
	decided := a.Status == Approved || a.Status == Rejected
	decision := "Итоговое решение"
	switch a.Status {
	case Approved:
		decision = "Одобрено"
	case Rejected:
		decision = "Отклонено"
	}
	return []StoryStep{
		{Date: &a.Date, Label: "Заявка подана", Note: "Заявка зарегистрирована", Done: true},
		{Label: "Рассмотрение комиссией", Done: a.Status == OnWork || decided},
		{Label: decision, Done: decided},
	}
}
