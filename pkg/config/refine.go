package config

import "go.rtnl.ai/confire"

// RefineConfig configures the calls to the deployed refinement releases (ported
// from the Compass2 refine_combined.py script). The releases live on an Endeavor
// deployment and are executed at {URL}/api/{agent}/{task} using an API key.
// The feature is disabled unless URL is set.
type RefineConfig struct {
	URL          string `desc:"the origin of the Endeavor deployment hosting the refinement releases, e.g. https://qa.guidelight.dev"`
	AuthURL      string `split_words:"true" desc:"the authenticate endpoint used to exchange the API key for a token, e.g. https://auth.qa.guidelight.dev/v1/authenticate"`
	ClientID     string `split_words:"true" desc:"the API key client ID used to call the refinement releases"`
	ClientSecret string `split_words:"true" desc:"the API key client secret used to call the refinement releases"`

	// Optional user tokens. When both are set they are used instead of the API key, so
	// calls carry a user identity. The refresh token renews the access token on a 401.
	AccessToken  string `split_words:"true" desc:"optional user access token used instead of the API key"`
	RefreshToken string `split_words:"true" desc:"optional user refresh token used to renew the access token"`

	// The combined refinement release (prompts, description, and model selection).
	CombinedAgent string `split_words:"true" desc:"the agent slug of the combined refinement release"`
	CombinedTask  string `split_words:"true" desc:"the task slug of the combined refinement release"`
	CombinedURL   string `split_words:"true" desc:"optional direct endpoint of the combined release; overrides URL, agent, and task"`

	// The model parameter tuning release.
	ModelParamsAgent string `split_words:"true" desc:"the agent slug of the model parameter refinement release"`
	ModelParamsTask  string `split_words:"true" desc:"the task slug of the model parameter refinement release"`
	ModelParamsURL   string `split_words:"true" desc:"optional direct endpoint of the model parameter release; overrides URL, agent, and task"`

	// The history refinement release (writes a whole new experiment from every experiment of a task).
	HistoryAgent string `split_words:"true" desc:"the agent slug of the experiment history refinement release"`
	HistoryTask  string `split_words:"true" desc:"the task slug of the experiment history refinement release"`
	HistoryURL   string `split_words:"true" desc:"optional direct endpoint of the history release; overrides URL, agent, and task"`

	// The LLM judge release (scores and comments on every generation of an experiment as the Compass user).
	JudgeAgent string `split_words:"true" desc:"the agent slug of the LLM judge release"`
	JudgeTask  string `split_words:"true" desc:"the task slug of the LLM judge release"`
	JudgeURL   string `split_words:"true" desc:"optional direct endpoint of the judge release; overrides URL, agent, and task"`
}

// Enabled returns true if the refinement releases have been configured.
func (c RefineConfig) Enabled() bool {
	return c.URL != ""
}

func (c RefineConfig) Validate() (err error) {
	if !c.Enabled() {
		return nil
	}

	if (c.AccessToken == "") != (c.RefreshToken == "") {
		err = confire.Join(err, confire.Invalid("refine", "accessToken", "access token and refresh token must be set together"))
	}

	if c.AuthURL == "" {
		err = confire.Join(err, confire.Required("refine", "authURL"))
	}

	// An API key is required unless user tokens are provided.
	if c.AccessToken == "" {
		if c.ClientID == "" {
			err = confire.Join(err, confire.Required("refine", "clientID"))
		}

		if c.ClientSecret == "" {
			err = confire.Join(err, confire.Required("refine", "clientSecret"))
		}
	}

	return err
}
