package character

type State struct {
	Name   string
	X      int
	Y      int
	HP     int
	Status string
}

func NewState(name string) *State {
	return &State{
		Name:   name,
		Status: "idle",
	}
}

func (s *State) SetPosition(x, y int) {
	s.X = x
	s.Y = y
}

func (s *State) SetHP(hp int) {
	s.HP = hp
}

func (s *State) SetStatus(status string) {
	s.Status = status
}

func (s *State) getState() State {
	return *s
}
