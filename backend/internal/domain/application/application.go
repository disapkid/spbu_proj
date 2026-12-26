package application

import (
	"fmt"
	"time"

	domainerrors "spbu_proj/internal/domain/errors"
)

type Application struct {
	ID           int64
	Title        string
	Summary      string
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
