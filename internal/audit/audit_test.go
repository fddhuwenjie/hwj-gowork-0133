package audit

import (
	"context"
	"testing"
)

func TestAuditService_Log(t *testing.T) {
	// 需要仓储实现，此处仅测试空实现防止编译错误
	_ = context.Background()
}
