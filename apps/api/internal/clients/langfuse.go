package clients

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
)

const (
	page    = 1000
	ceiling = 200_000
	limit   = 256 << 20
	chunk   = 1000
)

type Langfuse struct {
	base          *url.URL
	authorization string
	http          *http.Client
}

func NewLangfuse(base, public, secret string, client *http.Client) (*Langfuse, error) {
	parsed, err := url.Parse(strings.TrimRight(base, "/"))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("invalid Langfuse URL: %q", base)
	}
	return &Langfuse{
		base:          parsed,
		authorization: "Basic " + base64.StdEncoding.EncodeToString([]byte(public+":"+secret)),
		http:          client,
	}, nil
}

func (c *Langfuse) Base() *url.URL {
	copied := *c.base
	return &copied
}

func (c *Langfuse) Authorization() string {
	return c.authorization
}

func (c *Langfuse) Health(ctx context.Context) error {
	return c.get(ctx, "/api/public/health", nil, nil)
}

func (c *Langfuse) Observations(ctx context.Context, q domain.Query) ([]domain.Observation, error) {
	values := parameters(q)
	values.Set("limit", strconv.Itoa(page))
	seen := map[string]bool{}
	var rows []domain.Observation
	for {
		var out struct {
			Data []domain.Observation `json:"data"`
			Meta struct {
				Cursor string `json:"cursor"`
			} `json:"meta"`
		}
		if err := c.get(ctx, "/api/public/v2/observations", values, &out); err != nil {
			return nil, err
		}
		rows = append(rows, out.Data...)
		if len(rows) > ceiling {
			return nil, errors.New("too many observations, narrow the time range")
		}
		cursor := out.Meta.Cursor
		if cursor == "" {
			return rows, nil
		}
		if seen[cursor] {
			return nil, errors.New("the pagination cursor repeats")
		}
		seen[cursor] = true
		values.Set("cursor", cursor)
	}
}

func parameters(q domain.Query) url.Values {
	values := url.Values{}
	values.Set("fromStartTime", q.From.UTC().Format(time.RFC3339))
	values.Set("toStartTime", q.To.UTC().Format(time.RFC3339))
	for name, value := range map[string]string{"userId": q.User, "sessionId": q.Session, "traceId": q.Trace, "type": q.Type} {
		if value != "" {
			values.Set(name, value)
		}
	}
	if q.Root {
		values.Set("isRootObservation", "true")
	}
	if len(q.Fields) > 0 {
		values.Set("fields", strings.Join(q.Fields, ","))
	}
	if len(q.Expand) > 0 {
		values.Set("expandMetadata", strings.Join(q.Expand, ","))
	}
	return values
}

func (c *Langfuse) Delete(ctx context.Context, traces []string) error {
	target := c.base.JoinPath("/api/public/traces").String()
	for batch := range slices.Chunk(traces, chunk) {
		encoded, err := json.Marshal(map[string][]string{"traceIds": batch})
		if err != nil {
			return fmt.Errorf("encode the trace IDs: %w", err)
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodDelete, target, bytes.NewReader(encoded))
		if err != nil {
			return fmt.Errorf("request Langfuse: %w", err)
		}
		request.Header.Set("Content-Type", "application/json")
		if err := c.do(request, nil); err != nil {
			return err
		}
	}
	return nil
}

func (c *Langfuse) Models(ctx context.Context) ([]domain.Model, error) {
	var models []domain.Model
	for number := 1; ; number++ {
		var out struct {
			Data []domain.Model `json:"data"`
			Meta struct {
				Pages int `json:"totalPages"`
			} `json:"meta"`
		}
		if err := c.get(ctx, "/api/public/models", url.Values{"page": {strconv.Itoa(number)}, "limit": {"100"}}, &out); err != nil {
			return nil, err
		}
		models = append(models, out.Data...)
		if number >= out.Meta.Pages {
			return models, nil
		}
	}
}

func (c *Langfuse) get(ctx context.Context, path string, query url.Values, out any) error {
	target := c.base.JoinPath(path)
	target.RawQuery = query.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return fmt.Errorf("request Langfuse: %w", err)
	}
	return c.do(request, out)
}

func (c *Langfuse) do(request *http.Request, out any) error {
	request.Header.Set("Authorization", c.authorization)
	request.Header.Set("Accept", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("request Langfuse: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		return fmt.Errorf("%s %s on Langfuse returned %d: %s", request.Method, request.URL.Path, response.StatusCode, strings.TrimSpace(string(detail)))
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, limit)).Decode(out); err != nil {
		return fmt.Errorf("decode the Langfuse response of %s: %w", request.URL.Path, err)
	}
	return nil
}
