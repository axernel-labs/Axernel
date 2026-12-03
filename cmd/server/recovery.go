package server

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/Stackdome/Axernel-Strands/internal/handlers"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
)

func recoverPanics(next http.Handler, log logger.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}
			if recovered == http.ErrAbortHandler {
				panic(recovered)
			}
			err := fmt.Errorf("handler panicked: %v\n%s", recovered, debug.Stack())
			handlers.WriteError(r.Context(), w, log, err)
		}()
		next.ServeHTTP(w, r)
	})
}
