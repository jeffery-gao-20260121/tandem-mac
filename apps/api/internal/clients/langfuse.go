package clients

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

	"github.com/mspbots/tandem/apps/api/internal/domain"
)

const (
	page    = 1000
	ceiling = 200_000
	limit   = 256 << 20
)

type Langfuse struct {
	base          *url.URL
	authorization string
	http          *http.Client
}

func NewLangfuse(base, public, secret string, client *http.Client) (*Langfuse, error) {
	parsed, err := url.Parse(strings.TrimRight(base, "/"))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("无效的 Langfuse 地址：%q", base)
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

func (c *Langfuse) Health(ctx context.Context) (string, error) {
	var out struct {
		Version string `json:"version"`
	}
	if err := c.get(ctx, "/api/public/health", nil, &out); err != nil {
		return "", err
	}
	return out.Version, nil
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
			return nil, errors.New("观测太多，请缩小时间范围")
		}
		cursor := out.Meta.Cursor
		if cursor == "" {
			return rows, nil
		}
		if seen[cursor] {
			return nil, errors.New("分页游标重复")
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

func (c *Langfuse) get(ctx context.Context, path string, query url.Values, out any) error {
	target := c.base.JoinPath(path)
	target.RawQuery = query.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return fmt.Errorf("请求 Langfuse 失败：%w", err)
	}
	request.Header.Set("Authorization", c.authorization)
	request.Header.Set("Accept", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("请求 Langfuse 失败：%w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		return fmt.Errorf("请求 Langfuse 返回 %d：%s", response.StatusCode, strings.TrimSpace(string(detail)))
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, limit)).Decode(out); err != nil {
		return fmt.Errorf("解析 Langfuse 的 %s 响应失败：%w", path, err)
	}
	return nil
}
