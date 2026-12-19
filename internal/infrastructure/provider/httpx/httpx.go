// Package httpx 提供各 Provider driver 共用的 HTTP 响应大小限制和错误映射。
package httpx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/yy003x/sn-cli/internal/domain/contract"
)

const (
	MaxResponseBytes = int64(8 << 20)
	MaxErrorBytes    = int64(64 << 10)
)

func ReadLimited(reader io.Reader, limit int64) ([]byte, error) {
	value, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(value)) > limit {
		return nil, fmt.Errorf("response body exceeds %d bytes", limit)
	}
	return value, nil
}

// ProviderError 把非 2xx HTTP 响应映射为与 Provider 无关的 contract.Error，规范映射如下：
//
//	401 → authentication_failed（不可重试）
//	403 → permission_denied    （不可重试）
//	429 → rate_limited         （可重试；Retry-After 通过 RetryAfterMS 生效）
//	5xx → provider_unavailable （可重试）
//	其他状态 → protocol_error   （不可重试）
func ProviderError(provider string, status int, header http.Header, body []byte) *contract.Error {
	code := contract.ErrorProtocol
	retryable := false
	switch status {
	case http.StatusUnauthorized:
		code = contract.ErrorAuthenticationFailed
	case http.StatusForbidden:
		code = contract.ErrorPermissionDenied
	case http.StatusTooManyRequests:
		code = contract.ErrorRateLimited
		retryable = true
	default:
		if status >= 500 {
			code = contract.ErrorProviderUnavailable
			retryable = true
		}
	}
	message := strings.TrimSpace(string(body))
	if message == "" {
		message = http.StatusText(status)
	}
	return &contract.Error{
		Code: code, Phase: contract.PhaseProvider,
		Message: message, Retryable: retryable, HTTPStatus: status,
		Provider: provider, RetryAfterMS: RetryAfterMilliseconds(header.Get("Retry-After")),
	}
}

// NetworkError 把传输层或 context 错误映射为与 Provider 无关的 contract.Error，规范映射如下：
//
//	context.Canceled             → cancelled           （不可重试）
//	context.DeadlineExceeded     → timeout             （可重试）
//	Timeout() 为 true 的 net.Error → timeout             （可重试）
//	其他网络或传输错误             → provider_unavailable（可重试）
func NetworkError(provider string, err error) *contract.Error {
	code := contract.ErrorProviderUnavailable
	if errors.Is(err, context.Canceled) {
		code = contract.ErrorCancelled
	} else if errors.Is(err, context.DeadlineExceeded) {
		code = contract.ErrorTimeout
	} else {
		var networkError net.Error
		if errors.As(err, &networkError) && networkError.Timeout() {
			code = contract.ErrorTimeout
		}
	}
	return &contract.Error{
		Code: code, Phase: contract.PhaseProvider,
		Message: err.Error(), Retryable: code == contract.ErrorProviderUnavailable || code == contract.ErrorTimeout,
		Provider: provider,
	}
}

// ProtocolError returns a non-retryable protocol_error for an HTTP-completed
// but unusable provider response (for example a malformed body that cannot be
// decoded into the canonical model contract).
func ProtocolError(provider, message string) *contract.Error {
	return &contract.Error{
		Code: contract.ErrorProtocol, Phase: contract.PhaseProvider,
		Message: message, Provider: provider,
	}
}

func RetryAfterMilliseconds(value string) int64 {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
		if seconds < 0 {
			return 0
		}
		return seconds * 1000
	}
	when, err := http.ParseTime(value)
	if err != nil {
		return 0
	}
	wait := time.Until(when)
	if wait <= 0 {
		return 0
	}
	return wait.Milliseconds()
}
