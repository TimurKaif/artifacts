package commands

import (
	"encoding/json"
	"fmt"
)

func (e *Executor) Status() {
	resp, err := e.client.GetCharacter(e.char.Name)
	if err != nil {
		e.handleError(err)
		return
	}

	if err := checkResponse(resp); err != nil {
		e.handleError(err)
		return
	}

	var wrapper struct {
		Data CharacterInfo `json:"data"`
	}
	if err := json.Unmarshal(resp.Body, &wrapper); err != nil {
		e.handleError(fmt.Errorf("не удалось разобрать ответ: %w", err))
		return
	}

	if wrapper.Data.Name != "" {
		e.char.Name = wrapper.Data.Name
	}
	e.char.SetPosition(wrapper.Data.X, wrapper.Data.Y)
	e.char.SetHP(wrapper.Data.HP)
	e.char.SetStatus("idle")

	fmt.Printf("Персонаж: %s\n", e.char.Name)
	fmt.Printf("Позиция: X=%d, Y=%d\n", e.char.X, e.char.Y)
	fmt.Printf("Жизни: %d\n", e.char.HP)
	fmt.Printf("Статус: %s\n", e.char.Status)
}
