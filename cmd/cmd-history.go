package cmd

import (
	"encoding/json"
	"fmt"
	"sync"
)

var mutex sync.Mutex

func (c *Cmd) RecordCmd(cmdString string) {
	mutex.Lock()
	defer mutex.Unlock()
	c.CmdHistory = append(c.CmdHistory, cmdString)
}

func (c *Cmd) ShowCmdHistory() {
	for _, cmdValue := range c.CmdHistory {
		fmt.Println(cmdValue)
	}
}

func (c *Cmd) LoadCmdHistory() error {
	data, err := c.storage.Load()
	if err != nil {
		return err
	}
	err = json.Unmarshal(data, &c.CmdHistory)
	return err
}

func (c *Cmd) SaveCmdHistory() error {
	data, err := json.Marshal(c.CmdHistory)
	if err != nil {
		return err
	}
	err = c.storage.Save(data)
	return err
}
