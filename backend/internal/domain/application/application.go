package application

import (
	"fmt"
	"strings"
	"time"

	domainerrors "spbu_proj/internal/domain/errors"
)

type Application struct {
	ID           int64
	Revision     string
	Title        string
	AuthorName   string
	Department   string
	Status       Status
	Date         time.Time
	Achievements []Achievement
}

func NormalizeTitle(title string, required bool) (string, error) {
	title = strings.TrimSpace(title)
	if required && title == "" {
		return "", domainerrors.ErrMissingTitle
	}
	if strings.ContainsAny(title, "\r\n\x00") {
		return "", domainerrors.ErrInvalidTitle
	}
	return title, nil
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
