package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Alex13rus13/calendar/calendar"
	"github.com/Alex13rus13/calendar/events"
	"github.com/Alex13rus13/calendar/logger"
	"github.com/Alex13rus13/calendar/remainder"
	"github.com/Alex13rus13/calendar/storage"
	"github.com/c-bata/go-prompt"
	"github.com/google/shlex"
)

type Cmd struct {
	calendar   *calendar.Calendar
	CmdHistory []string
	storage    storage.Store
}

func NewCmd(c *calendar.Calendar, cmdStorage storage.Store) *Cmd {
	return &Cmd{
		calendar:   c,
		CmdHistory: make([]string, 0),
		storage:    cmdStorage,
	}
}

func (c *Cmd) executor(input string) {
	c.RecordCmd(input)
	logger.Info(input)
	if input == "" {
		fmt.Println(emptyCommandMessage)
		fmt.Println(enterCommandHelpMessage)
		return
	}
	parts, err := shlex.Split(input)

	if err != nil {
		fmt.Printf(commandCollectionErrorMessage, err)
		c.RecordCmd(commandCollectionErrorMessage)
		logger.Error(commandCollectionErrorMessage)
		return
	}

	cmd := strings.ToLower(parts[0])
	c.RecordCmd(cmd)
	logger.Info(cmd)

	switch cmd {
	case "add":
		if len(parts) < 4 {
			fmt.Println(annotationAdd)
			c.RecordCmd(annotationAdd)
			logger.Info(annotationAdd)
			return
		}

		title := parts[1]
		date := parts[2]
		priority := parts[3]

		e, err := c.calendar.AddEvent(title, date, priority)
		if err != nil {
			fmt.Printf(addErrorMessage, err)
			c.RecordCmd(addErrorMessage)
			logger.Error(addErrorMessage)
		} else {
			fmt.Printf(addEventMessage, e.Title)
			c.RecordCmd(addEventMessage)
			logger.Info(addEventMessage)
		}

	case "remove":
		if len(parts) < 2 {
			fmt.Println(annotationRemove)
			c.RecordCmd(annotationRemove)
			logger.Info(annotationRemove)
			return
		}
		title := parts[1]

		if c.calendar.ISEventNoExists(title) {
			fmt.Println(noExistEventMessage)
			c.RecordCmd(noExistEventMessage)
			logger.Info(noExistEventMessage)
			return
		}
		identicalEvents := c.calendar.FilterIdenticalEvents(title)
		var err error
		if len(identicalEvents) == 0 {
			id := c.calendar.GetEventID(title)
			err = c.calendar.DeleteEvent(id)
		}
		id := c.GetIDIdenticalEvent(identicalEvents)

		err = c.calendar.DeleteEvent(id)
		if err != nil {
			fmt.Printf(removeErrorMessage, err)
			c.RecordCmd(removeErrorMessage)
			logger.Error(removeErrorMessage)

		} else {
			fmt.Printf(removeEventMessage, title)
			c.RecordCmd(removeEventMessage)
			logger.Info(removeEventMessage)
		}

	case "update":
		if len(parts) < 4 {
			fmt.Println(annotationUpdate)
			c.RecordCmd(annotationUpdate)
			logger.Info(annotationUpdate)
			return
		}

		title := parts[1]
		date := parts[2]
		priority := parts[3]
		if c.calendar.ISEventNoExists(title) {
			fmt.Println(noExistEventMessage)
			c.RecordCmd(noExistEventMessage)
			logger.Info(noExistEventMessage)
			return
		}
		identicalEvents := c.calendar.FilterIdenticalEvents(title)
		var err error

		if len(identicalEvents) == 0 {
			id := c.calendar.GetEventID(title)
			err = c.calendar.EditEvent(id, title, date, priority)
		}

		id := c.GetIDIdenticalEvent(identicalEvents)
		err = c.calendar.EditEvent(id, title, date, priority)
		if err != nil {
			fmt.Printf(updateErrorMessage, err)
			c.RecordCmd(updateErrorMessage)
			logger.Error(updateErrorMessage)

		} else {
			fmt.Printf(updateEventMessage, title)
			c.RecordCmd(updateEventMessage)
			logger.Info(updateEventMessage)
		}

	case "remind":
		if len(parts) < 4 {
			fmt.Println(annotationRemindMessage)
			c.RecordCmd(annotationRemindMessage)
			logger.Info(annotationRemindMessage)
			return
		}
		title := parts[1]
		message := parts[2]
		time := parts[3]

		if c.calendar.ISEventNoExists(title) {
			fmt.Println(noExistEventMessage)
			c.RecordCmd(noExistEventMessage)
			logger.Info(noExistEventMessage)
			return
		}
		identicalEvents := c.calendar.FilterIdenticalEvents(title)
		var err error

		if len(identicalEvents) == 0 {
			id := c.calendar.GetEventID(title)
			err = c.calendar.SetEventRemainder(id, message, time)
		}

		id := c.GetIDIdenticalEvent(identicalEvents)
		err = c.calendar.SetEventRemainder(id, message, time)

		if errors.Is(err, remainder.ErrEmptyMessage) {
			fmt.Println("Can't set reminder with empty message")
			c.RecordCmd("Can't set reminder with empty message")
			logger.Error("Can't set reminder with empty message")
		} else {
			fmt.Printf(remindMessage, title, message, time)
			c.RecordCmd(remindMessage)
			logger.Info(remindMessage)
		}

	case "stop":
		if len(parts) < 3 {
			fmt.Println(annotationStopRemindMessage)
			c.RecordCmd(annotationStopRemindMessage)
			logger.Info(annotationStopRemindMessage)
			return
		}
		secondCommand := parts[1]
		if secondCommand != "remind" {
			fmt.Println(annotationRemindMessage)
			c.RecordCmd(annotationRemindMessage)
			logger.Info(annotationRemindMessage)
			return
		}
		title := parts[2]
		if c.calendar.ISEventNoExists(title) {
			fmt.Println(noExistEventMessage)
			c.RecordCmd(noExistEventMessage)
			logger.Info(noExistEventMessage)
		}
		id := c.calendar.GetEventID(title)
		err := c.calendar.CanselEventRemainder(id)
		if err != nil {
			fmt.Printf(remindErrorMessage, err)
			c.RecordCmd(remindErrorMessage)
			logger.Error(remindErrorMessage)
		} else {
			fmt.Printf(remindStopMessage, title)
			c.RecordCmd(remindStopMessage)
			logger.Info(remindStopMessage)
		}

	case "show":
		secondCommand := parts[1]
		if secondCommand != "remind" {
			fmt.Println(annotationShowRemindMessage)
			c.RecordCmd(annotationShowRemindMessage)
			logger.Info(annotationShowRemindMessage)
			return
		}
		c.calendar.ShowAllRemainder()
	case "list":
		events := c.calendar.GetEvent()
		for _, value := range events {
			fmt.Println("Event --", value.Title, "Date of the event --", value.StartAt.Format(timeFormat), " Priority--", value.Priority)
		}

	case "help":
		c.ShowHelp()

	case "cmd":
		c.ShowCmdHistory()

	case "exit":
		err := c.calendar.Save()
		if err != nil {
			fmt.Printf(saveErrorMessage, err)
			c.RecordCmd(saveErrorMessage)
			logger.Error(saveErrorMessage)
		}
		err = c.SaveCmdHistory()
		if err != nil {
			fmt.Printf(saveErrorMessage, err)
			c.RecordCmd(saveErrorMessage)
			logger.Error(saveErrorMessage)
		}

		close(c.calendar.Notification)
		logger.File.Close()
		os.Exit(0)
	default:
		fmt.Println(unknownCommandMessage)
		fmt.Println(enterCommandHelpMessage)

		c.RecordCmd(unknownCommandMessage)
		c.RecordCmd(enterCommandHelpMessage)
		logger.Info(unknownCommandMessage)
		logger.Error(enterCommandHelpMessage)
	}
}

func (c *Cmd) completer(d prompt.Document) []prompt.Suggest {
	suggestions := []prompt.Suggest{
		{Text: "add", Description: "Add event"},
		{Text: "list", Description: "Show all events"},
		{Text: "remove", Description: "Delete event"},
		{Text: "update", Description: "Change event"},
		{Text: "help", Description: "Show help"},
		{Text: "exit", Description: "Exit the program"},
		{Text: "remind", Description: "Set reminder"},
		{Text: "stop remind", Description: "Delete reminder"},
		{Text: "show remind", Description: "Show event reminder"},
	}
	return prompt.FilterHasPrefix(suggestions, d.GetWordBeforeCursor(), true)
}

func (c *Cmd) GetIDIdenticalEvent(events map[string]*events.Event) string {
	fmt.Println(eventSelectionMessage)
	for id, event := range events {
		fmt.Println("Event --", event.Title, "Date of the event --", event.StartAt.Format(timeFormat), " Priority--", event.Priority, "Event ID --", id)
	}
	var id string
	for {
		scanner := bufio.NewScanner(os.Stdin)
		fmt.Print("Enter desired event: > ")
		scanner.Scan()
		id = scanner.Text()
		if id == "" {
			fmt.Print("You haven't entered anything :(")
			return ""
		}
		break
	}
	return id
}

func (c *Cmd) Run() {
	c.ShowHelp()
	p := prompt.New(
		c.executor,
		c.completer,
		prompt.OptionPrefix(">"),
	)

	go func() {
		for message := range c.calendar.Notification {
			fmt.Printf(remindNotifyMessage, message)
			c.RecordCmd(remindNotifyMessage)
			logger.Info(remindNotifyMessage)
		}
	}()
	p.Run()
}
