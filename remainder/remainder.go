package remainder

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrEmptyMessage = errors.New("message is empty")

type Remainder struct {
	Message string
	RemTime time.Duration
	Sent    bool
	timer   *time.Timer
	Notify  func(string)
}

func NewRemainder(message string, remTime time.Duration, Notify func(string)) (*Remainder, error) {
	if len(strings.TrimSpace(message)) == 0 {
		return nil, fmt.Errorf("can't create reminder: %w", ErrEmptyMessage)
	}
	r := &Remainder{
		Message: message,
		RemTime: remTime,
		Sent:    false,
		timer:   nil,
		Notify:  Notify,
	}
	r.Start()
	return r, nil
}

func (r *Remainder) Start() {
	r.timer = time.AfterFunc(r.RemTime, r.Send)
}

func (r *Remainder) Send() {
	if r.Sent {
		return
	}
	r.Notify(r.Message)
	r.Sent = true
}

func (r *Remainder) Stop() {
	r.timer.Stop()
}
