package models

type Failure struct {
	Problem Problem `json:"error"`
	Status  int     `json:"-"`
}

type Problem struct {
	Code    string `json:"code" doc:"Error code" example:"forbidden"`
	Message string `json:"message" doc:"Human-readable message" example:"Forbidden"`
}

func (f *Failure) Error() string {
	return f.Problem.Message
}

func (f *Failure) GetStatus() int {
	return f.Status
}
