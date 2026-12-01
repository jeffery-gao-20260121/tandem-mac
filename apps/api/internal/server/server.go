package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

type key int

const (
	idKey key = iota
	notesKey
)

type notes struct {
	mu    sync.Mutex
	attrs []any
}

type recorder struct {
	http.ResponseWriter
	status int
	size   int64
}

func (r *recorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *recorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	written, err := r.ResponseWriter.Write(body)
	r.size += int64(written)
	return written, err
}

func (r *recorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func Wrap(next http.Handler, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		id := identifier()
		w.Header().Set("X-Request-Id", id)
		tags := &notes{}
		ctx := context.WithValue(context.WithValue(r.Context(), idKey, id), notesKey, tags)
		rec := &recorder{ResponseWriter: w}
		defer func() {
			failure := recover()
			reason, _ := failure.(error)
			aborted := errors.Is(reason, http.ErrAbortHandler)
			if failure != nil && !aborted {
				log.ErrorContext(ctx, "panic", "request", id, "error", fmt.Sprint(failure), "stack", string(debug.Stack()))
				if rec.status == 0 {
					Fail(rec, http.StatusInternalServerError, "internal", "internal error")
				}
			}
			status := rec.status
			if status == 0 {
				status = http.StatusOK
			}
			attrs := []any{"request", id, "method", r.Method, "path", r.URL.Path, "status", status, "ms", time.Since(started).Milliseconds(), "in", r.ContentLength, "out", rec.size}
			tags.mu.Lock()
			attrs = append(attrs, tags.attrs...)
			tags.mu.Unlock()
			log.InfoContext(ctx, "request", attrs...)
			if aborted {
				panic(failure)
			}
		}()
		next.ServeHTTP(rec, r.WithContext(ctx))
	})
}

func Tag(ctx context.Context, attrs ...any) {
	if tags, ok := ctx.Value(notesKey).(*notes); ok {
		tags.mu.Lock()
		tags.attrs = append(tags.attrs, attrs...)
		tags.mu.Unlock()
	}
}

func Request(ctx context.Context) string {
	id, _ := ctx.Value(idKey).(string)
	return id
}

func JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

type problem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func Fail(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, map[string]problem{"error": {Code: code, Message: message}})
}

func Missing(w http.ResponseWriter, _ *http.Request) {
	Fail(w, http.StatusNotFound, "not_found", "not found")
}

func Client(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		first, _, _ := strings.Cut(forwarded, ",")
		return strings.TrimSpace(first)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func identifier() string {
	var raw [16]byte
	_, _ = rand.Read(raw[:])
	return hex.EncodeToString(raw[:])
}
