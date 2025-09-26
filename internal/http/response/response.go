package response

import "net/http"

type StatusCatchWriter struct {
	http.ResponseWriter
	Status int
}

func (ss *StatusCatchWriter) Write(bytes []byte) (int, error) {
	if ss.Status == 0 {
		ss.Status = http.StatusOK
	}
	return ss.ResponseWriter.Write(bytes)
}

func (ss *StatusCatchWriter) WriteHeader(statusCode int) {
	ss.Status = statusCode
	ss.ResponseWriter.WriteHeader(statusCode)
}
