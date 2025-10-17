package http

import (
	"net/http"
)

var (
	ContentTypeMessage     = "Content-Type"
	ApplicationJsonMessage = "application/json"
)

type ResponseFailure struct {
	Error  ErrorDetail `json:"error"`
	Status int         `json:"status"`
}

type ErrorDetail struct {
	Msg string `json:"msg"`
}

type ResponseSuccess struct {
	Result   interface{} `json:"result"`
	MetaData interface{} `json:"meta_data"`
	Status   int64       `json:"status"`
}

func MakeResponseSuccess(req interface{}) ResponseSuccess {

	//jData, err := json.Marshal(&req)
	//if err != nil {
	//	MakeErrorResponseWithCode(http.StatusInternalServerError, err)
	//	return ResponseSuccess{}
	//}

	return ResponseSuccess{
		Result: req.(interface{}),
		Status: http.StatusOK,
	}
}

func MakeErrorResponseWithCode(code int, err error) *ResponseFailure {
	return &ResponseFailure{
		Error: ErrorDetail{
			Msg: err.Error(),
		},
		Status: code,
	}
}
