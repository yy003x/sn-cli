package managedsession

import (
	"fmt"
	"time"
)

// NewMaintenanceService 只组装会话查询与恢复能力，不加载 Profile 或 Provider 配置；
// 返回的服务有意不具备执行能力，避免维护命令触发模型或 CLI 调用。
func NewMaintenanceService(store *Store) (*Service, error) {
	if store == nil {
		return nil, fmt.Errorf("session store is required")
	}
	service := &Service{store: store, now: time.Now}
	if err := service.cleanupInvocationManifests(); err != nil {
		return nil, fmt.Errorf("clean private invocation manifests: %w", err)
	}
	if err := service.reconcileStaleSessions(); err != nil {
		return nil, fmt.Errorf("reconcile Session store: %w", err)
	}
	return service, nil
}
