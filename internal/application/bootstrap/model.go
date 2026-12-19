// Package bootstrap 装配 Profile、模型调用、认证、执行日志和文件会话服务，供命令入口使用。
package bootstrap

import (
	"fmt"
	"time"

	"github.com/yy003x/sn-cli/internal/application/auth"
	"github.com/yy003x/sn-cli/internal/domain/identity"
	"github.com/yy003x/sn-cli/internal/infrastructure/codexauth"
	"github.com/yy003x/sn-cli/internal/infrastructure/executionlog"
	"github.com/yy003x/sn-cli/internal/infrastructure/layout"
	"github.com/yy003x/sn-cli/internal/infrastructure/model"
	"github.com/yy003x/sn-cli/internal/infrastructure/profile"
	"github.com/yy003x/sn-cli/internal/infrastructure/provider/anthropic"
	"github.com/yy003x/sn-cli/internal/infrastructure/provider/openai"
	"github.com/yy003x/sn-cli/internal/infrastructure/provider/openairesponses"
)

// Services 只包含 Profile 和裸模型服务，重试由产品装配层选择。
type Services struct {
	Profiles *profile.Catalog
	Models   *model.Service
}

func Load(
	paths layout.Paths,
	reservedProfileIDs ...string,
) (*Services, error) {
	profiles, err := profile.Load(paths.ConfigDir, reservedProfileIDs...)
	if err != nil {
		return nil, err
	}
	models, err := model.NewService(
		profiles.ModelCatalog(),
		map[model.DriverName]model.Driver{
			model.DriverOpenAIChatCompletions: openai.New(nil),
			model.DriverAnthropicMessages:     anthropic.New(nil),
			model.DriverOpenAIResponses:       openairesponses.New(nil),
			model.DriverOpenAICodexResponses:  openairesponses.NewCodex(nil),
		},
		model.ServiceOptions{CallObserver: executionCallObserver(paths.LogsDir), Credentials: Auth(paths).Resolve},
	)
	if err != nil {
		return nil, fmt.Errorf("build model service: %w", err)
	}
	return &Services{Profiles: profiles, Models: models}, nil
}

func Auth(paths layout.Paths) *auth.Service {
	return auth.New(codexauth.Store{StateDir: paths.StateDir}, codexauth.NewClient(nil))
}

func executionCallObserver(logsDir string) model.CallObserver {
	return func(call model.CallObservation) {
		if len(call.Attempts) == 0 {
			return
		}
		callID, err := identity.New("call")
		if err != nil {
			return
		}
		attempts := make([]executionlog.APIAttempt, len(call.Attempts))
		for index, attempt := range call.Attempts {
			attempts[index] = executionlog.APIAttempt{
				Attempt: index + 1, Request: attempt.Wire.Request,
				Response: attempt.Wire.Response, Error: attempt.Error,
			}
		}
		_ = executionlog.AppendAPI(logsDir, executionlog.APIRecord{
			Time:      time.Now(),
			Namespace: executionlog.Namespace(call.Origin.Namespace),
			Profile:   call.ProfileID,
			Source:    call.Origin.Source,
			CallID:    callID,
			Attempts:  attempts,
			Error:     call.Error,
		})
	}
}
