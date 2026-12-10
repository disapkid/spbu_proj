package model

import "time"

type Status string

const (
	Submitted Status = "submitted"
	OnWork    Status = "on_work"
	Approved  Status = "approved"
)

type Fields struct {
	Title, Summary string
}

type Changes struct {
	Title, Summary *string
}

type Application struct {
	ID int64
	Fields
	Department string
	Status     Status
	Date       time.Time
	Documents  []Document
}

type Document struct {
	Key, Name, ContentType string
	Size                   int64
}

type StoryStep struct {
	Date        *time.Time
	Label, Note string
	Done        bool
}

func (a Application) Story() []StoryStep {
	approved := a.Status == Approved
	decision := "Итоговое решение"
	if approved {
		decision = "Одобрено"
	}
	return []StoryStep{
		{Date: &a.Date, Label: "Заявка подана", Note: "Заявка зарегистрирована", Done: true},
		{Label: "Рассмотрение комиссией", Done: a.Status == OnWork || approved},
		{Label: decision, Done: approved},
	}
}
