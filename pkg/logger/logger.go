package logger

import (
	"context"
	"fmt"
	"go.uber.org/zap"
	"math/rand"
	"net/http"
	"strconv"
	"taskworker/internal/http/response"
	"time"
)

type Interface interface {
	Infof(template string, args ...interface{})
}
type Logger struct {
	zap.SugaredLogger
}

var _ Interface = (*Logger)(nil)

func NewLogger() Logger {
	log, _ := zap.NewDevelopment()
	sugar := log.Sugar()
	return Logger{*sugar}
}

func (l *Logger) Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := fmt.Sprintf("%05d", rand.Intn(99999))
		ctx := context.WithValue(r.Context(), "reqId", id)
		method := r.Method
		path := r.URL.Path
		start := time.Now()
		resp := response.StatusCatchWriter{ResponseWriter: w, Status: http.StatusOK}
		next.ServeHTTP(&resp, r.WithContext(ctx))

		dur := time.Since(start).String()
		l.Infof("[req-%s] %s %s - %s - %s", id, method, path, strconv.Itoa(resp.Status), dur)

	})
}
