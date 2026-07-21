package horizon

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth/credtest"
	horizonconfig "go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/openai"
)

// A simple runner that uses the ChatCompletions API to execute tasks with no database
// integration or other dependencies. This should not be used in production, but is a
// temporary runner to get us going with compass integration.
type Runner struct {
	client *openai.ChatCompletionsClient
}

func LoadRunner() (_ horizon.Runner, err error) {
	var conf config.Config
	if conf, err = config.Get(); err != nil {
		return nil, err
	}

	// Convert the inference config to a provider config.
	// TODO: this is a temporary conversion, the provider config should come from stored providers
	providerConf := horizonconfig.Provider{
		APIType:           types.APITypeOpenAIChatCompletions,
		Credentials:       credtest.APIKey(conf.Inference.APIKey),
		InferenceEndpoint: conf.Inference.EndpointURL,
	}

	runner := &Runner{}
	if runner.client, err = openai.NewChatCompletions(providerConf); err != nil {
		return nil, err
	}

	return runner, nil
}

func (r *Runner) Prepare(ctx context.Context, task *horizon.Task) error {
	return nil
}

func (r *Runner) Generate(ctx context.Context, request *horizon.Request) (*horizon.Response, error) {
	return r.client.Generate(ctx, request)
}

func (r *Runner) Finalize(ctx context.Context, result *horizon.Result) error {
	return nil
}
