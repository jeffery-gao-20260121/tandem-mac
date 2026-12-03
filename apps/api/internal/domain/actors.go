package domain

type Actor interface {
	Label() string
}

type System struct{}

func (System) Label() string {
	return "system"
}
