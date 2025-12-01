package cmd

const timeFormat = "2006/01/02 15:04"

const (
	annotationAdd                 = "Format: add \"event name\" \"date and time\"\"priority\""
	annotationRemove              = "Format: remove \"event name\""
	annotationUpdate              = "Format: update \"event name\" \"date and time\"\"priority\""
	annotationRemindMessage       = "Format: remind \"event name\" \"message\"\"time duration\""
	annotationStopRemindMessage   = "Format: stop remind \"event name\""
	annotationShowRemindMessage   = "Format: show remind"
	commandCollectionErrorMessage = "Data collection error: %v"
	addErrorMessage               = "Error adding:%v"
	updateErrorMessage            = "Change error:%v"
	removeErrorMessage            = "Deletion error:%v"
	saveErrorMessage              = "Saving error: %v"
	addEventMessage               = "Event %s added"
	removeEventMessage            = "Deleted: %s"
	updateEventMessage            = "Event changed %s"
	unknownCommandMessage         = "Unknown command:"
	enterCommandHelpMessage       = "Enter 'help' to show the operation instructions and a list of commands"
	remindErrorMessage            = "Error in setting the reminder: %v"
	remindMessage                 = "For event %q, a reminder has been set with the message %q, via %s\n"
	remindStopMessage             = "Event reminders %s, deleted"
	remindNotifyMessage           = "We remind you ! %v :"
	emptyCommandMessage           = "You enter an empty command, so nothing will work."
	noExistEventMessage           = "The event does not exist"
)

const eventSelectionMessage = "You have events with the same titles  \nSelect the appropriate one and enter the event ID"
