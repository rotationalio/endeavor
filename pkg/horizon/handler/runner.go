package handler

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/openai"
)

// A simple runner that uses the ChatCompletions API to execute tasks with no database
// integration or other dependencies. This should not be used in production, but is a
// temporary runner to get us going with compass integration.
type Runner struct {
	client *openai.ChatCompletionsClient
}

func LoadRunner(conf horizon.Config) (_ horizon.Runner, err error) {

	// Convert the inference config to a client config.
	// TODO: this is a temporary conversion, the client config should be based on providers
	clientConf := client.Config{
		Type: enum.ClientTypeInference,
		Credentials: &client.Credentials{
			Type:   client.AuthTypeAPIKey,
			APIKey: conf.APIKey,
		},
		Endpoint: conf.EndpointURL,
	}

	runner := &Runner{}
	if runner.client, err = openai.NewChatCompletions(clientConf); err != nil {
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
