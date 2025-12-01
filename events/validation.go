package events

import (
	"errors"
	"regexp"
	"time"

	"github.com/araddon/dateparse"
)

func ValidationDate(dataStr string) (time.Time, error) {
	date, err := dateparse.ParseAny(dataStr)
	if err != nil {
		return date, errors.New(invalidDateError)
	}

	return date, nil
}

func ValidationText(text string) error {
	pattern := "^[а-яА-Я0-9 ]{1,100}$"
	matched, err := regexp.MatchString(pattern, text)
	if err != nil && !matched {
		return errors.New("invalid text")
	}
	return nil
}
