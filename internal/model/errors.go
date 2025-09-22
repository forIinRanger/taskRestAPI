package models

type ErrItem struct {
	Field   string `json:"field"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

type Error struct {
	Code    string    `json:"code"`
	Message string    `json:"message"`
	Details []ErrItem `json:"details"`
}
type ErrorResponse struct {
	Error     Error  `json:"error"`
	RequestId string `json:"requestId"`
}
