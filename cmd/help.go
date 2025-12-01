package cmd

import "fmt"

var HelpMessage []string = []string{
	"<------------Welcome to the calendar------------>",
	"To record an event, use the 'add' command",
	annotationAdd,
	"To delete an event, use the 'remove' command",
	annotationRemove,
	"To change the event, use the 'update' command",
	annotationUpdate,
	"To set a reminder for an event, use remind",
	annotationRemindMessage,
	"To view events: list",
	"To exit: exit",
}

func (c *Cmd) ShowHelp() {
	for _, value := range HelpMessage {
		fmt.Println(value)
	}
}
