package mix

import (
	"context"
	"fmt"
	"strings"
)

func HandleDispatch(ctx context.Context, endpoint string, payload []byte) error {
	if strings.TrimSpace(endpoint) == "" {
		return fmt.Errorf("empty Mix endpoint")
	}
	// 736: 透传上游 ctx，使热仓闸撤除(取消)能传到外呼读循环，
	// 协程即时随 ctx 终止醒来，而非等到客户端 3s 超时。
	return PostOutbound(ctx, endpoint, payload)
}
