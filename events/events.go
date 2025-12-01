package events

import (
	"errors"
	"time"

	"github.com/Alex13rus13/calendar/priority"
	"github.com/Alex13rus13/calendar/remainder"
	"github.com/google/uuid"
)

type Event struct {
	ID        string               `json:"id"`
	Title     string               `json:"title"`
	StartAt   time.Time            `json:"start_at"`
	Priority  priority.Priority    `json:"priority"`
	Remainder *remainder.Remainder `json:"-"`
}

func NewEvent(title string, dateStr string, priorityStr string) (*Event, error) {
	date, err := ValidationDate(dateStr)
	if err != nil {
		return nil, err
	}
	err = ValidationText(title)
	if err != nil {
		return nil, err
	}
	p := priority.Priority(priorityStr)
	err = p.Validate()
	if err != nil {
		return nil, err
	}

	return &Event{
		ID:        GetNextID(),
		Title:     title,
		StartAt:   date,
		Priority:  p,
		Remainder: nil,
	}, nil
}

func GetNextID() string {
	return uuid.New().String()
}

func (e *Event) UpdateEvent(title string, dateStr string, priorityStr string) error {
	date, err := ValidationDate(dateStr)
	if err != nil {
		return err
	}
	err = ValidationText(title)
	if err != nil {
		return err
	}
	p := priority.Priority(priorityStr)
	err = p.Validate()
	if err != nil {
		return err
	}

	e.Title = title
	e.StartAt = date
	e.Priority = p
	return nil
}

func (e *Event) AddRemainder(message string, durationStr string, Notify func(string)) error {
	remTime, err := time.ParseDuration(durationStr)
	if err != nil {
		return errors.New(invalidRemindTimeError)
	}
	err = ValidationText(message)
	if err != nil {
		return err
	}
	e.Remainder, err = remainder.NewRemainder(message, remTime, Notify)
	if err != nil {
		return err
	}
	return nil
}

func (e *Event) RemoveRemainder() {
	e.Remainder.Stop()
	e.Remainder = nil
}
