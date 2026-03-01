package models

type Res struct {
	Status int    `json:"status"`
	Msg    string `json:"msg"`
	Data   any    `json:"data"`
}

type ErrRes struct {
	Status int    `json:"status"`
	Err    string `json:"error"`
}
