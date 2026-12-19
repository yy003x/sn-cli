package managedsession

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/yy003x/sn-cli/internal/domain/contract"
	"github.com/yy003x/sn-cli/internal/infrastructure/command"
	"github.com/yy003x/sn-cli/internal/infrastructure/model"
	"github.com/yy003x/sn-cli/internal/infrastructure/profile"
)

func TestResponsesSessionRejectedBeforeCreatingFacts(t *testing.T) {
	for _, value := range []model.Profile{
		{Driver: model.DriverOpenAIResponses, BaseURL: "https://example.invalid/v1", Model: "fixture", Timeout: "1m"},
		{Driver: model.DriverOpenAICodexResponses, Endpoint: model.OpenAICodexEndpoint, Model: "fixture", Timeout: "1m"},
	} {
		t.Run(string(value.Driver), func(t *testing.T) { assertResponsesSessionRejected(t, value) })
	}
}

func assertResponsesSessionRejected(t *testing.T, value model.Profile) {
	t.Helper()
	generator := &scriptedGenerator{}
	service := newTestService(t, generator, nil, nil)
	commands, err := command.NewCatalog(map[string]command.Profile{})
	if err != nil {
		t.Fatal(err)
	}
	models, err := model.NewCatalog(map[string]model.Profile{"api": value})
	if err != nil {
		t.Fatal(err)
	}
	service.profiles, err = profile.NewCatalog(commands, models)
	if err != nil {
		t.Fatal(err)
	}
	request := RunRequest{ProfileID: "api", Input: "hello"}
	_, prepareErr := service.PrepareRunRequest(request)
	_, runErr := service.Run(context.Background(), request)
	for _, contractErr := range []*contract.Error{prepareErr, runErr} {
		if contractErr == nil || contractErr.Code != contract.ErrorInvalidRequest || !strings.Contains(contractErr.Message, "single calls only") {
			t.Fatalf("error=%v", contractErr)
		}
	}
	values, err := service.List(ListFilter{})
	if err != nil || len(values) != 0 || len(generator.requests) != 0 {
		t.Fatalf("sessions=%v requests=%d err=%v", values, len(generator.requests), err)
	}
}

func TestAPIConfigDigestIncludesResolvedEndpoint(t *testing.T) {
	modelProfile := model.Profile{Driver: model.DriverOpenAIChatCompletions, BaseURL: "https://example.invalid/v1", Model: "fixture", Timeout: "1m"}
	entry := profile.Entry{ID: "api", Kind: profile.KindModel, Model: &modelProfile}
	actual, err := profileConfigDigest(entry)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := json.Marshal(modelProfile)
	if err != nil {
		t.Fatal(err)
	}
	// 摘要必须包含解析后的 endpoint，因此不能等于只序列化 Profile 的摘要。
	expected, err := json.Marshal(struct {
		*model.Profile
		ResolvedEndpoint string `json:"resolved_endpoint"`
	}{&modelProfile, "https://example.invalid/v1/chat/completions"})
	if err != nil {
		t.Fatal(err)
	}
	if actual != digest(expected) || actual == digest(plain) {
		t.Fatalf("API digest did not freeze resolved URL: %s", actual)
	}
}
