package events

import (
	"testing"
)

func TestValidationText(t *testing.T) {
	value1 := "Вышел зайка на лужайку и немного прикорнул 333"
	err1 := ValidationText(value1)
	if err1 != nil {
		t.Error("Не ожидалось ошибки а получилось вот", err1)
	}

	value2 := "Вышел зайка на лужайку и немного прикорнул 333 и еще что то там сделал нам нужно набрать больше ста символов"
	err2 := ValidationText(value2)
	if err2 == nil {
		t.Error("Все верно отработало превышено количесво символов", err2)
	}

	value3 := "Bunny went out onto the lawn and took a nap"
	err3 := ValidationText(value3)
	if err3 == nil {
		t.Error("Все верно отработало, а у нас патерн на русском а текст на английском", err2)
	}

}
