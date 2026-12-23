// Package contract 定义与 Provider 无关的稳定 Go/JSON 契约，供 CLI 执行事件、文件会话和 CLI 输出共用。
package contract

import (
	"encoding/json"
	"fmt"
	"time"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

type EventType string

const (
	// EventExecutorMessageDelta 定义当前流程使用的固定值（无量纲），取值来源为本实现约定。
	EventExecutorMessageDelta EventType = "executor.message.delta"
	// EventExecutorMessage 定义当前流程使用的固定值（无量纲），取值来源为本实现约定。
	EventExecutorMessage EventType = "executor.message"
	// EventExecutorToolStarted 定义当前流程使用的固定值（无量纲），取值来源为本实现约定。
	EventExecutorToolStarted EventType = "executor.tool.started"
	// EventExecutorToolCompleted 定义当前流程使用的固定值（无量纲），取值来源为本实现约定。
	EventExecutorToolCompleted EventType = "executor.tool.completed"
	// EventExecutorNative 定义当前流程使用的固定值（无量纲），取值来源为本实现约定。
	EventExecutorNative EventType = "executor.event"
)

// ErrorCode 是整个契约共用、与 Provider 无关的错误分类。
type ErrorCode string

const (
	ErrorInvalidRequest          ErrorCode = "invalid_request"
	ErrorTimeout                 ErrorCode = "timeout"
	ErrorProviderUnavailable     ErrorCode = "provider_unavailable"
	ErrorInvalidProviderResponse ErrorCode = "invalid_provider_response"
	ErrorContextOverflow         ErrorCode = "context_overflow"
	ErrorCancelled               ErrorCode = "cancelled"
	ErrorConflict                ErrorCode = "conflict"
	ErrorNotFound                ErrorCode = "not_found"
	ErrorInternal                ErrorCode = "internal"
)

type ErrorPhase string

const (
	PhaseRequest   ErrorPhase = "request"
	PhaseProfile   ErrorPhase = "profile"
	PhaseTransport ErrorPhase = "transport"
	PhaseRun       ErrorPhase = "run"
)

// Message 是文件会话 messages.jsonl 的消息记录。content_parts、tool_calls、tool_call_id
// 与 is_error 只出现在迁移前的历史 API Turn 中；会话按严格 JSON 解码，字段必须保留才能读取历史。
type Message struct {
	Role         Role          `json:"role"`
	Content      string        `json:"content,omitempty"`
	ContentParts []ContentPart `json:"content_parts,omitempty"`
	ToolCalls    []ToolCall    `json:"tool_calls,omitempty"`
	ToolCallID   string        `json:"tool_call_id,omitempty"`
	IsError      bool          `json:"is_error,omitempty"`
}

// ContentPart is a Provider-neutral user-message part kept for historical
// messages; content and content_parts are mutually exclusive.
type ContentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

// ImageURL is a vision image reference. URL is either an https/http locator
// or a data:image/<type>;base64,... value.
type ImageURL struct {
	URL string `json:"url"`
}

// Clone returns an independent copy, including tool-call arguments and image URLs.
func (message Message) Clone() Message {
	clone := message
	if len(message.ContentParts) > 0 {
		clone.ContentParts = make([]ContentPart, len(message.ContentParts))
		copy(clone.ContentParts, message.ContentParts)
		for index := range clone.ContentParts {
			if clone.ContentParts[index].ImageURL != nil {
				url := *clone.ContentParts[index].ImageURL
				clone.ContentParts[index].ImageURL = &url
			}
		}
	}
	if len(message.ToolCalls) > 0 {
		clone.ToolCalls = make([]ToolCall, len(message.ToolCalls))
		copy(clone.ToolCalls, message.ToolCalls)
		for index := range clone.ToolCalls {
			clone.ToolCalls[index].Arguments = append(
				json.RawMessage(nil), message.ToolCalls[index].Arguments...,
			)
		}
	}
	return clone
}

type ToolCall struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type Event struct {
	Sequence uint64         `json:"sequence"`
	Time     *time.Time     `json:"time,omitempty"`
	Type     EventType      `json:"type"`
	Executor *ExecutorEvent `json:"executor,omitempty"`
}

// ExecutorEvent 是 CLI executor 流式 stdout 归一化事件的 payload：由
// command adapter 把原生记录翻译而来，只携带 Provider-neutral 字段和
// 有界原生摘录，不落完整原始记录。
const MaxExecutorEventDataBytes = 4096

type ExecutorEvent struct {
	NativeType string          `json:"native_type,omitempty"`
	ID         string          `json:"id,omitempty"`
	Name       string          `json:"name,omitempty"`
	Text       string          `json:"text,omitempty"`
	IsError    bool            `json:"is_error,omitempty"`
	Data       json.RawMessage `json:"data,omitempty"`
}

// Error 的 retry/http/provider 字段只由迁移前的 API Turn 写入；会话事实按严格 JSON
// 解码，保留字段才能读取历史记录。
type Error struct {
	Code         ErrorCode  `json:"code"`
	Phase        ErrorPhase `json:"phase"`
	Message      string     `json:"message"`
	Retryable    bool       `json:"retryable"`
	RetryAfterMS int64      `json:"retry_after_ms,omitempty"`
	HTTPStatus   int        `json:"http_status,omitempty"`
	Provider     string     `json:"provider,omitempty"`
	RequestID    string     `json:"request_id,omitempty"`
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("%s/%s: %s", e.Phase, e.Code, e.Message)
}

type EventSink func(Event) error
