package model

type Response struct {
	Result         string `json:"result"`
	Data           any    `json:"data,omitempty"`
	BreakdownError string `json:"breakdown_error,omitempty"`
}

type ResponseBase struct {
	Body struct {
		Data any `json:"data"`
	}
}
