package contract

import (
	"encoding/json"
	"fmt"
)

// Validate 校验 command adapter 归一化出的 executor 事件：每类事件只携带 executor
// payload，且必填字段与原生摘录边界符合契约。
func (event Event) Validate() error {
	if event.Sequence == 0 {
		return fmt.Errorf("event sequence must be positive")
	}
	executor := event.Executor
	switch event.Type {
	case EventExecutorMessageDelta, EventExecutorMessage:
		if executor == nil || executor.Text == "" {
			return fmt.Errorf("%s requires executor text", event.Type)
		}
	case EventExecutorToolStarted:
		if executor == nil || executor.ID == "" || executor.Name == "" {
			return fmt.Errorf("%s requires executor tool metadata", event.Type)
		}
	case EventExecutorToolCompleted:
		if executor == nil || executor.ID == "" {
			return fmt.Errorf("%s requires executor tool metadata", event.Type)
		}
	case EventExecutorNative:
		if executor == nil || executor.NativeType == "" {
			return fmt.Errorf("%s requires executor native metadata", event.Type)
		}
	default:
		return fmt.Errorf("unsupported event type %q", event.Type)
	}
	if err := executor.validate(); err != nil {
		return fmt.Errorf("%s: %w", event.Type, err)
	}
	return nil
}

// validate 校验 executor payload 的字段边界：原生摘录必须是有界 JSON 值。
func (value ExecutorEvent) validate() error {
	if len(value.Data) > MaxExecutorEventDataBytes {
		return fmt.Errorf(
			"executor data exceeds %d bytes", MaxExecutorEventDataBytes,
		)
	}
	if len(value.Data) > 0 && !json.Valid(value.Data) {
		return fmt.Errorf("executor data must be valid JSON")
	}
	return nil
}
