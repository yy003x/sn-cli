package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/yy003x/sn-cli/internal/domain/contract"
	"github.com/yy003x/sn-cli/internal/infrastructure/model"
)

func runRawModelCall(
	ctx context.Context,
	generator model.Generator,
	request contract.GenerateRequest,
	output *cliOutput,
) error {
	var last *model.Attempt
	ctx = model.WithAttemptObserver(ctx, func(attempt model.Attempt) {
		last = &attempt
	})
	_, contractErr := generator.Generate(ctx, request)
	if last == nil {
		if contractErr != nil {
			return contractErr
		}
		return fmt.Errorf("raw Provider attempt diagnostics are unavailable")
	}
	// 原始输出是最终发送的请求体和响应 JSON，不套 sn-cli 输出信封；完整重试历史只写入执行日志。
	var response any
	if wire := last.Wire.Response; wire != nil && len(wire.Data) > 0 {
		if wire.Format == "sse" || wire.Format == "" && strings.Contains(strings.ToLower(wire.Headers["Content-Type"]), "text/event-stream") {
			response = wire.Data
		} else {
			response = wire.Data[0]
		}
	}
	writeErr := output.encodeJSON(last.Wire.Request.Body)
	if writeErr == nil {
		writeErr = output.encodeJSON(response)
	}
	if contractErr != nil {
		return errors.Join(contractErr, writeErr)
	}
	return writeErr
}
