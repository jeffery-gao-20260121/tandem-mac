package langfuse

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	page    = 1000
	ceiling = 200_000
	body    = 256 << 20
)

type Client struct {
	base          *url.URL
	authorization string
	http          *http.Client
}

type Error struct {
	Status int
	Body   string
}

func (e *Error) Error() string {
	return fmt.Sprintf("langfuse: status %d: %s", e.Status, e.Body)
}

type Observation struct {
	ID       string           `json:"id"`
	Trace    string           `json:"traceId"`
	Parent   string           `json:"parentObservationId"`
	Type     string           `json:"type"`
	Name     string           `json:"name"`
	Start    time.Time        `json:"startTime"`
	End      *time.Time       `json:"endTime"`
	Level    string           `json:"level"`
	User     string           `json:"userId"`
	Session  string           `json:"sessionId"`
	Input    json.RawMessage  `json:"input"`
	Output   json.RawMessage  `json:"output"`
	Metadata map[string]any   `json:"metadata"`
	Usage    map[string]int64 `json:"usageDetails"`
}

type Query struct {
	From    time.Time
	To      time.Time
	User    string
	Session string
	Trace   string
	Type    string
	Root    bool
	Fields  []string
	Expand  []string
}

func New(base, public, secret string, client *http.Client) (*Client, error) {
	parsed, err := url.Parse(strings.TrimRight(base, "/"))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("langfuse: invalid base url %q", base)
	}
	return &Client{
		base:          parsed,
		authorization: "Basic " + base64.StdEncoding.EncodeToString([]byte(public+":"+secret)),
		http:          client,
	}, nil
}

func (c *Client) Base() *url.URL {
	copied := *c.base
	return &copied
}

func (c *Client) Authorization() string {
	return c.authorization
}

func (c *Client) Health(ctx context.Context) (string, error) {
	var out struct {
		Version string `json:"version"`
	}
	if err := c.get(ctx, "/api/public/health", nil, &out); err != nil {
		return "", err
	}
	return out.Version, nil
}

func (c *Client) Observations(ctx context.Context, q Query) ([]Observation, error) {
	values := q.values()
	values.Set("limit", strconv.Itoa(page))
	seen := map[string]bool{}
	var rows []Observation
	for {
		var out struct {
			Data []Observation `json:"data"`
			Meta struct {
				Cursor string `json:"cursor"`
			} `json:"meta"`
		}
		if err := c.get(ctx, "/api/public/v2/observations", values, &out); err != nil {
			return nil, err
		}
		rows = append(rows, out.Data...)
		if len(rows) > ceiling {
			return nil, errors.New("langfuse: too many observations, narrow the time range")
		}
		cursor := out.Meta.Cursor
		if cursor == "" {
			return rows, nil
		}
		if seen[cursor] {
			return nil, errors.New("langfuse: pagination cursor repeated")
		}
		seen[cursor] = true
		values.Set("cursor", cursor)
	}
}

func (q Query) values() url.Values {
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

func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	target := c.base.JoinPath(path)
	target.RawQuery = query.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return fmt.Errorf("langfuse: %w", err)
	}
	request.Header.Set("Authorization", c.authorization)
	request.Header.Set("Accept", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("langfuse: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		return &Error{Status: response.StatusCode, Body: strings.TrimSpace(string(detail))}
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, body)).Decode(out); err != nil {
		return fmt.Errorf("langfuse: decode %s: %w", path, err)
	}
	return nil
}
