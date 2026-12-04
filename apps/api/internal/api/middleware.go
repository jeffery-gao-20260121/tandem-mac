package api

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

const limit = 10 << 20

type notesKey struct{}

type notes struct {
	mu         sync.Mutex
	attributes []any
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

func wrap(next http.Handler, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		id := identifier()
		w.Header().Set("X-Request-Id", id)
		tags := &notes{}
		ctx := context.WithValue(r.Context(), notesKey{}, tags)
		rec := &recorder{ResponseWriter: w}
		defer func() {
			failure := recover()
			reason, _ := failure.(error)
			aborted := errors.Is(reason, http.ErrAbortHandler)
			if failure != nil && !aborted {
				log.ErrorContext(ctx, "request panicked", "request", id, "error", fmt.Sprint(failure), "stack", string(debug.Stack()))
				if rec.status == 0 {
					refuse(rec, http.StatusInternalServerError, "internal", "Internal error")
				}
			}
			status := rec.status
			if status == 0 {
				status = http.StatusOK
			}
			level := slog.LevelInfo
			if status >= http.StatusInternalServerError {
				level = slog.LevelWarn
			}
			attributes := []any{"request", id, "method", r.Method, "path", r.URL.Path, "status", status, "duration", time.Since(started).Milliseconds(), "in", r.ContentLength, "out", rec.size}
			tags.mu.Lock()
			attributes = append(attributes, tags.attributes...)
			tags.mu.Unlock()
			log.Log(ctx, level, "request", attributes...)
			if aborted {
				panic(failure)
			}
		}()
		if r.ContentLength > limit {
			refuse(rec, http.StatusRequestEntityTooLarge, "payload_too_large", "The request body is larger than 10 MB")
			return
		}
		limited := r.WithContext(ctx)
		limited.Body = http.MaxBytesReader(rec, r.Body, limit)
		next.ServeHTTP(rec, limited)
	})
}

func inflate(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if !strings.EqualFold(strings.TrimSpace(ctx.Header("Content-Encoding")), "gzip") {
			next(ctx)
			return
		}
		request, _ := humago.Unwrap(ctx)
		reader, err := gzip.NewReader(request.Body)
		if err != nil {
			_ = huma.WriteErr(api, ctx, http.StatusBadRequest, "The request body is not valid gzip")
			return
		}
		ceiling := ctx.Operation().MaxBodyBytes
		body, err := io.ReadAll(io.LimitReader(reader, ceiling+1))
		var large *http.MaxBytesError
		switch {
		case errors.As(err, &large) || int64(len(body)) > ceiling:
			_ = huma.WriteErr(api, ctx, http.StatusRequestEntityTooLarge, fmt.Sprintf("The decompressed request body is larger than %d bytes", ceiling))
			return
		case err != nil:
			_ = huma.WriteErr(api, ctx, http.StatusBadRequest, "The request body is not valid gzip")
			return
		}
		request.Body = io.NopCloser(bytes.NewReader(body))
		request.ContentLength = int64(len(body))
		request.Header.Del("Content-Encoding")
		next(ctx)
	}
}

func tag(ctx context.Context, attributes ...any) {
	if tags, ok := ctx.Value(notesKey{}).(*notes); ok {
		tags.mu.Lock()
		tags.attributes = append(tags.attributes, attributes...)
		tags.mu.Unlock()
	}
}

func address(r *http.Request) string {
	if values := r.Header.Values("X-Forwarded-For"); len(values) > 0 {
		entries := strings.Split(values[len(values)-1], ",")
		if last := strings.TrimSpace(entries[len(entries)-1]); last != "" {
			return last
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func missing(w http.ResponseWriter, _ *http.Request) {
	refuse(w, http.StatusNotFound, "not_found", "Endpoint not found")
}

func identifier() string {
	var raw [16]byte
	_, _ = rand.Read(raw[:])
	return hex.EncodeToString(raw[:])
}
