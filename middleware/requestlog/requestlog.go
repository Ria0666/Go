//go:build !solution

package requestlog

import (
	"crypto/rand"
	"encoding/hex"
	"runtime/debug"
	"time"

	"net/http"

	"github.com/felixge/httpsnoop"
	"go.uber.org/zap"
)

func Log(logger *zap.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqID := generateID()
			fields := []zap.Field{
				zap.String("request_id", reqID),
				zap.String("path", r.URL.Path),
				zap.String("method", r.Method),
			}

			logger.Info("request started", fields...)

			code := 200
			hooks := httpsnoop.Hooks{
				WriteHeader: func(nextFn httpsnoop.WriteHeaderFunc) httpsnoop.WriteHeaderFunc {
					return func(c int) {
						code = c
						nextFn(c)
					}
				},
				Write: func(nextFn httpsnoop.WriteFunc) httpsnoop.WriteFunc {
					return func(p []byte) (int, error) {
						if code == 0 {
							code = 200
						}
						return nextFn(p)
					}
				},
			}
			wrapped := httpsnoop.Wrap(w, hooks)

			start := time.Now()
			defer func() {
				d := time.Since(start)

				if rec := recover(); rec != nil {
					logger.Error("request panicked",
						append(fields,
							zap.Duration("duration", d),
							zap.Int("status_code", code),
							zap.Any("panic", rec),
							zap.ByteString("stack", debug.Stack()),
						)...,
					)
					panic(rec)
				}

				logger.Info("request finished",
					append(fields,
						zap.Duration("duration", d),
						zap.Int("status_code", code),
					)...,
				)
			}()

			next.ServeHTTP(wrapped, r)
		})
	}
}

func generateID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return hex.EncodeToString([]byte(time.Now().Format(time.RFC3339Nano)))
	}
	return hex.EncodeToString(b[:])
}
