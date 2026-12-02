package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) Enabled(ctx context.Context, namespace, key string) (bool, error) {
	value, err := s.store.Policy(ctx, schemas.PolicyParams{Key: key, Namespace: namespace})
	if repositories.Missing(err) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("读取开关 %s 失败：%w", key, err)
	}
	var enabled bool
	if err := json.Unmarshal(value, &enabled); err != nil {
		return false, fmt.Errorf("开关 %s 不是布尔值：%w", key, err)
	}
	return enabled, nil
}
