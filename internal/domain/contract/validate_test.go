package contract

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExecutorEventValidation(t *testing.T) {
	for _, event := range []Event{
		{Sequence: 1, Type: EventExecutorMessage, Executor: &ExecutorEvent{Text: "ok"}},
		{Sequence: 2, Type: EventExecutorToolStarted, Executor: &ExecutorEvent{ID: "t1", Name: "bash"}},
		{Sequence: 3, Type: EventExecutorToolCompleted, Executor: &ExecutorEvent{ID: "t1"}},
		{Sequence: 4, Type: EventExecutorNative, Executor: &ExecutorEvent{
			NativeType: "turn.started", Data: json.RawMessage(`{"ok":true}`),
		}},
	} {
		if err := event.Validate(); err != nil {
			t.Fatalf("%s: %v", event.Type, err)
		}
	}
	for name, event := range map[string]Event{
		"zero sequence":   {Type: EventExecutorMessage, Executor: &ExecutorEvent{Text: "ok"}},
		"missing payload": {Sequence: 1, Type: EventExecutorMessage},
		"missing text":    {Sequence: 1, Type: EventExecutorMessageDelta, Executor: &ExecutorEvent{}},
		"tool without name": {
			Sequence: 1, Type: EventExecutorToolStarted, Executor: &ExecutorEvent{ID: "t1"},
		},
		"invalid data": {Sequence: 1, Type: EventExecutorNative, Executor: &ExecutorEvent{
			NativeType: "x", Data: json.RawMessage(`{`),
		}},
		"oversized data": {Sequence: 1, Type: EventExecutorNative, Executor: &ExecutorEvent{
			NativeType: "x",
			Data:       json.RawMessage(`"` + strings.Repeat("a", MaxExecutorEventDataBytes) + `"`),
		}},
		"unsupported type": {Sequence: 1, Type: "model.started", Executor: &ExecutorEvent{Text: "ok"}},
	} {
		if err := event.Validate(); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
}
