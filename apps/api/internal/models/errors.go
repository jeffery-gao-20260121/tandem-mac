package models

type Failure struct {
	Problem Problem `json:"error"`
	Status  int     `json:"-"`
}

type Problem struct {
	Code    string `json:"code" doc:"错误码，见接入层.md 的错误码表" example:"forbidden"`
	Message string `json:"message" doc:"给人看的说明" example:"没有权限"`
}

func (f *Failure) Error() string {
	return f.Problem.Message
}

func (f *Failure) GetStatus() int {
	return f.Status
}
