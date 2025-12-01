package calendar

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Alex13rus13/calendar/events"
	"github.com/Alex13rus13/calendar/storage"
	"github.com/google/uuid"
)

var (
	missingEventErrors = errors.New("missing events")
	invalidIDErrors    = errors.New("invalid id")
)

type Calendar struct {
	calendarEvents map[string]*events.Event
	storage        storage.Store
	Notification   chan string
}

func NewCalendar(s storage.Store) *Calendar {
	return &Calendar{
		calendarEvents: make(map[string]*events.Event),
		storage:        s,
		Notification:   make(chan string),
	}
}

func (c *Calendar) AddEvent(title string, dataStr string, priority string) (*events.Event, error) {
	e, err := events.NewEvent(title, dataStr, priority)
	if err != nil {
		return e, err
	}
	c.calendarEvents[e.ID] = e
	return e, nil
}

func (c *Calendar) DeleteEvent(id string) error {
	if !c.IsValidID(id) {
		return invalidIDErrors
	}
	e, exists := c.calendarEvents[id]
	if !exists {
		return missingEventErrors
	}
	delete(c.calendarEvents, e.ID)
	return nil
}

func (c *Calendar) EditEvent(id string, title string, dateStr string, priority string) error {
	if !c.IsValidID(id) {
		return invalidIDErrors
	}
	e, exists := c.calendarEvents[id]
	if !exists {
		return missingEventErrors
	}
	err := e.UpdateEvent(title, dateStr, priority)
	return err
}

func (c *Calendar) GetEvent() map[string]*events.Event {
	return c.calendarEvents
}

func (c *Calendar) Save() error {
	data, err := json.Marshal(c.calendarEvents)
	if err != nil {
		return err
	}
	err = c.storage.Save(data)
	return err
}

func (c *Calendar) Load() error {
	data, err := c.storage.Load()
	if err != nil {
		return err
	}
	err = json.Unmarshal(data, &c.calendarEvents)
	return err
}

func (c *Calendar) GetEventID(title string) string {
	for id, e := range c.calendarEvents {
		if e.Title == title {
			return id
		}
	}
	return ""
}

func (c *Calendar) SetEventRemainder(id string, message string, dataStr string) error {
	e, exists := c.calendarEvents[id]
	if !exists {
		return missingEventErrors
	}
	err := e.AddRemainder(message, dataStr, c.Notify)
	return err
}

func (c *Calendar) CanselEventRemainder(id string) error {
	e, exist := c.calendarEvents[id]
	if !exist {
		return missingEventErrors
	}
	e.RemoveRemainder()
	return nil
}

func (c *Calendar) Notify(message string) {
	c.Notification <- message
}

func (c *Calendar) ShowAllRemainder() {
	for _, event := range c.calendarEvents {
		if event.Remainder != nil {
			fmt.Printf(" There is a reminder for the %v event with the message %v, after %v time ", event.Title, event.Remainder.Message, event.Remainder.RemTime)
		}
	}
}

func (c *Calendar) FilterIdenticalEvents(title string) map[string]*events.Event {
	identicalEvents := make(map[string]*events.Event)
	for id, event := range c.calendarEvents {
		if title == event.Title {
			identicalEvents[id] = event
		}
	}
	return identicalEvents
}

func (c *Calendar) ISEventNoExists(title string) bool {
	for _, event := range c.calendarEvents {
		if title == event.Title {
			return false
		}
	}
	return true
}

func (c *Calendar) IsValidID(id string) bool {
	err := uuid.Validate(id)
	return err == nil
}
