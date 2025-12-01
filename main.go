package main

import (
	"fmt"

	"github.com/Alex13rus13/calendar/calendar"
	"github.com/Alex13rus13/calendar/cmd"
	"github.com/Alex13rus13/calendar/logger"
	"github.com/Alex13rus13/calendar/storage"
)

func main() {

	zs := storage.NewZipStorage("./storage/calendar.zip")
	js := storage.NewJsonStorage("./cmd/cmd.json")

	errorInitLogger := logger.InitLogger("./logger/app.log")
	if errorInitLogger != nil {
		fmt.Printf("Error in logger initialization: %v", errorInitLogger)
	}

	c := calendar.NewCalendar(zs)
	errorLoadCalendar := c.Load()
	if errorLoadCalendar != nil {
		fmt.Printf("Download error: %v", errorLoadCalendar)
	}
	cli := cmd.NewCmd(c, js)
	errorLoadCmdHistory := cli.LoadCmdHistory()
	if errorLoadCmdHistory != nil {
		fmt.Printf("Download cmd error: %v", errorLoadCmdHistory)
	}

	cli.Run()

}
