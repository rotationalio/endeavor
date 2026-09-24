/*
Scene provides well structured template contexts and functionality for HTML template
rendering. We chose the word "scene" to represent the context since "context" is an
overloaded term and milieu was too hard to spell.
*/
package scene

import (
	"maps"
	"net/url"
	"sync"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/compass"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/csrf"
)

var (
	// Compute the version of the package at runtime so it is static for all contexts.
	version      = pkg.Version(false)
	shortVersion = pkg.Version(true)
	revision     = pkg.GitVersion
	buildDate    = pkg.BuildDate

	// Set quarterdeck-related URLs
	logoutURL      = "#"
	quarterdeckURL = ""

	// CSRF namespaces and cookie names (will be set upon scene configuration)
	csrfNameCache         sync.Map
	quarterdeckNamespace  = ""
	quarterdeckCSRFCookie = ""
	quarterdeckCSRFHeader = ""
	endeavorNamespace     = ""
	endeavorCSRFCookie    = ""
	endeavorCSRFHeader    = ""
)

// Keys for default Scene context items
const (
	Version               = "Version"
	ShortVersion          = "ShortVersion"
	Revision              = "Revision"
	BuildDate             = "BuildDate"
	Page                  = "Page"
	IsAuthenticated       = "IsAuthenticated"
	User                  = "User"
	LogoutURL             = "LogoutURL"
	APIData               = "APIData"
	SessionData           = "SessionData"
	Path                  = "Path"
	UserID                = "UserID"
	Resource              = "Resource"
	Name                  = "Name"
	ResourceURL           = "ResourceURL"
	References            = "References"
	QuarterdeckURL        = "QuarterdeckURL"
	QuarterdeckNamespace  = "QuarterdeckNamespace"
	QuarterdeckCSRFCookie = "QuarterdeckCSRFCookie"
	QuarterdeckCSRFHeader = "QuarterdeckCSRFHeader"
	EndeavorCSRFNamespace = "EndeavorCSRFNamespace"
	EndeavorCSRFCookie    = "EndeavorCSRFCookie"
	EndeavorCSRFHeader    = "EndeavorCSRFHeader"
)

type Scene map[string]any

func New(c *gin.Context) Scene {
	if c == nil {
		return Scene{
			Version:               version,
			ShortVersion:          shortVersion,
			Revision:              revision,
			BuildDate:             buildDate,
			LogoutURL:             logoutURL,
			QuarterdeckURL:        quarterdeckURL,
			QuarterdeckNamespace:  quarterdeckNamespace,
			QuarterdeckCSRFCookie: quarterdeckCSRFCookie,
			QuarterdeckCSRFHeader: quarterdeckCSRFHeader,
			EndeavorCSRFNamespace: endeavorNamespace,
			EndeavorCSRFCookie:    endeavorCSRFCookie,
			EndeavorCSRFHeader:    endeavorCSRFHeader,
			SessionData:           &Session{},
		}
	}

	// Create the basic context
	context := Scene{
		Version:               version,
		ShortVersion:          shortVersion,
		Revision:              revision,
		BuildDate:             buildDate,
		LogoutURL:             logoutURL,
		QuarterdeckURL:        quarterdeckURL,
		QuarterdeckNamespace:  quarterdeckNamespace,
		QuarterdeckCSRFCookie: quarterdeckCSRFCookie,
		QuarterdeckCSRFHeader: quarterdeckCSRFHeader,
		EndeavorCSRFNamespace: endeavorNamespace,
		EndeavorCSRFCookie:    endeavorCSRFCookie,
		EndeavorCSRFHeader:    endeavorCSRFHeader,
	}

	// Set path from the gin context
	context[Path] = c.Request.URL.Path

	// Does the user exist in the gin context?
	if claims, err := auth.GetClaims(c); err != nil {
		context[IsAuthenticated] = false
		context[User] = nil
	} else {
		context[IsAuthenticated] = true
		context[User] = claims
		if _, userID, err := claims.SubjectID(); err == nil {
			context[UserID] = userID.String()
		}
	}

	// Fetch any session data from the gin context
	context[SessionData] = GetSession(c)
	return context
}

func (s Scene) Update(o Scene) Scene {
	maps.Copy(s, o)
	return s
}

func (s Scene) WithAPIData(data any) Scene {
	s[APIData] = data
	return s
}

func (s Scene) ForPage(page string) Scene {
	s[Page] = page
	return s
}

// Configures the public Quarterdeck browser origin and CSRF request names.
func (s Scene) WithQuarterdeck(origin, namespace string) Scene {
	cookie, header := cachedCSRFNames(namespace, false)
	s[QuarterdeckURL] = origin
	s[QuarterdeckNamespace] = namespace
	s[QuarterdeckCSRFCookie] = cookie
	s[QuarterdeckCSRFHeader] = header
	return s
}

// WithResource sets the type of object and the name, usually for generic modals like
// the delete modal where there is just a confirmation message. Note that the resource
// should implement a URL() method to return the URL of the object.
func (s Scene) WithResource(resource resource.Resource, name, url string, references ...resource.Reference) Scene {
	s[Resource] = resource
	s[Name] = name
	s[ResourceURL] = url
	s[References] = references
	return s
}

//===========================================================================
// Scene API Data Related Helpers
//===========================================================================

func (s Scene) IsAuthenticated() bool {
	if a, ok := s[IsAuthenticated]; ok {
		return a.(bool)
	}
	return false
}

func (s Scene) User() *auth.Claims {
	if s.IsAuthenticated() {
		if claims, ok := s[User]; ok {
			if user, ok := claims.(*auth.Claims); ok {
				return user
			}
		}
	}
	return nil
}

func (s Scene) Session() *Session {
	if session, ok := s[SessionData]; ok {
		if out, ok := session.(*Session); ok && out != nil {
			return out
		}
	}
	return &Session{}
}

func (s Scene) IntegrationList() *api.IntegrationList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.IntegrationList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) IntegrationDetail() *api.Integration {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Integration); ok {
			return out
		}
	}
	return nil
}

func (s Scene) UserList() *api.UserList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.UserList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) AgentList() *api.AgentList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.AgentList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) AgentDetail() *api.Agent {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Agent); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ExperimentList() *api.ExperimentList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ExperimentList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ExperimentDetail() *api.Experiment {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Experiment); ok {
			return out
		}
	}
	return nil
}

func (s Scene) TaskList() *api.TaskList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.TaskList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) TaskDetail() *api.Task {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Task); ok {
			return out
		}
	}
	return nil
}

func (s Scene) Release() *api.Release {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Release); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ReleaseTestOutput() *api.ReleaseTestResponse {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ReleaseTestResponse); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ReleaseList() *api.ReleaseList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ReleaseList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ReleasesOptions() *api.ReleasesOptions {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ReleasesOptions); ok {
			return out
		}
	}
	return nil
}

func (s Scene) TaskDeployment() *api.TaskEnvironments {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.TaskEnvironments); ok {
			return out
		}
	}
	return nil
}

func (s Scene) TaskUsage() *api.TaskTraffic {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.TaskTraffic); ok {
			return out
		}
	}
	return nil
}

func (s Scene) MetricDetail() *api.Metric {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Metric); ok {
			return out
		}
	}
	return nil
}

func (s Scene) MetricsList() *api.MetricsList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.MetricsList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) TestCaseList() *api.TestCaseList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.TestCaseList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) TestCaseDetail() *api.TestCase {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.TestCase); ok {
			return out
		}
	}
	return nil
}

func (s Scene) TestCaseVersionDetail() *api.TestCaseVersion {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.TestCaseVersion); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ModelResultList() *api.GenerationList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.GenerationList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) GenerationList() *api.GenerationList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.GenerationList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) GenerationDetail() *api.Generation {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Generation); ok {
			return out
		}
	}
	return nil
}

func (s Scene) RenderedPrompt() *api.RenderedPrompt {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.RenderedPrompt); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ReviewersList() *api.ReviewList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ReviewList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) CommentList() *api.CommentList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.CommentList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) EvaluationList() *api.EvaluationList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.EvaluationList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) EvaluationSummaryList() *api.EvaluationSummary {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.EvaluationSummary); ok {
			return out
		}
	}
	return nil
}

func (s Scene) EvaluationComparison() *api.EvaluationComparison {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.EvaluationComparison); ok {
			return out
		}
	}
	return nil
}

func (s Scene) NotificationList() *api.NotificationList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.NotificationList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) NotificationUpdate() *api.Notification {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Notification); ok {
			return out
		}
	}
	return nil
}

func (s Scene) CompassDomain() *compass.GenerateDomainResponse {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*compass.GenerateDomainResponse); ok {
			return out
		}
	}
	return nil
}

func (s Scene) CompassPreviewAgent() *compass.GenerateAgentPreviewResponse {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*compass.GenerateAgentPreviewResponse); ok {
			return out
		}
	}
	return nil
}

func (s Scene) CompassTasks() *compass.GenerateTasksAndMetricsResponse {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*compass.GenerateTasksAndMetricsResponse); ok {
			return out
		}
	}
	return nil
}

func (s Scene) CompassTestCases() *compass.CompassTasksAndMetricsResponse {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*compass.CompassTasksAndMetricsResponse); ok {
			return out
		}
	}
	return nil
}

func (s Scene) CompassTestCasesList() *compass.GenerateTestCasesResponse {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*compass.GenerateTestCasesResponse); ok {
			return out
		}
	}
	return nil
}

func (s Scene) CompassExperiments() *compass.CompassTestCasesResponse {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*compass.CompassTestCasesResponse); ok {
			return out
		}
	}
	return nil
}

func (s Scene) CompassExperimentsList() *compass.GenerateExperimentsResponse {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*compass.GenerateExperimentsResponse); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ProviderList() *api.ProviderList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ProviderList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ProviderDetail() *api.Provider {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Provider); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ProviderTestConnectivity() *api.ProviderStatusResponse {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(api.ProviderStatusResponse); ok {
			return &out
		}
		if out, ok := data.(*api.ProviderStatusResponse); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ProviderCredentialList() *api.ProviderCredentialList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ProviderCredentialList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ProviderSelectList() *api.ProviderSelectList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ProviderSelectList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ProviderDefaultOptions() *api.ProviderDefaultOptions {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ProviderDefaultOptions); ok {
			return out
		}
	}
	return nil
}

func (s Scene) PolicyTypeSelectList() *api.PolicyTypeSelectList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.PolicyTypeSelectList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) PolicyFormOptions() *api.PolicyFormOptions {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.PolicyFormOptions); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ModelGovernancePolicy() *api.ModelGovernancePolicy {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ModelGovernancePolicy); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ModelGovernancePolicyList() *api.ModelGovernancePolicyList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ModelGovernancePolicyList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) AuthTypeSelectList() *api.AuthTypeSelectList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.AuthTypeSelectList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) AuthCredentialOptions() *api.AuthCredentialOptions {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.AuthCredentialOptions); ok {
			return out
		}
	}
	return nil
}

func (s Scene) MimeTypeOptions() []media.Type {
	if data, ok := s[APIData]; ok {
		if out, ok := data.([]media.Type); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ModelList() *api.ModelList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ModelList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ModelDetail() *api.Model {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Model); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ModelUsage() *api.ModelUsage {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.ModelUsage); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ModelParameters() api.ModelParameters {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(api.ModelParameters); ok {
			return out
		}
	}
	return nil
}

func (s Scene) MediaThumbnail() *api.MediaThumbnail {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.MediaThumbnail); ok {
			return out
		}
	}
	return nil
}

func (s Scene) TokenCountResult() *api.TokenCountResult {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.TokenCountResult); ok {
			return out
		}
	}
	return nil
}

//===========================================================================
// Configure the Scene from the Environment
//===========================================================================

func Configure(c config.Config) {
	// Configure the quarterdeck-related URLs.
	logoutURL = c.Auth.LogoutURL()
	quarterdeckURL = c.Auth.QuarterdeckURL

	// Configure the quarterdeck CSRF namespace and cookies.
	quarterdeckNamespace = c.Auth.QuarterdeckCSRFNamespace
	quarterdeckCSRFCookie, quarterdeckCSRFHeader = cachedCSRFNames(quarterdeckNamespace, false)

	// Configure the endeavor CSRF namespace and cookies.
	endeavorNamespace = c.CSRF.Namespace
	endeavorCSRFCookie, endeavorCSRFHeader = cachedCSRFNames(endeavorNamespace, secureCSRFCookies(c.Origin))
}

// Cache the names derived from Gimlet because the same namespace is used while
// rendering many pages. Safe to use concurrently.
func cachedCSRFNames(namespace string, hostOnly bool) (string, string) {
	cacheKey := namespace
	if hostOnly {
		cacheKey += "|host"
	}
	if cached, ok := csrfNameCache.Load(cacheKey); ok {
		names := cached.([2]string)
		return names[0], names[1]
	}

	cookie, header := csrfNames(namespace, hostOnly)
	cached, _ := csrfNameCache.LoadOrStore(cacheKey, [2]string{cookie, header})
	names := cached.([2]string)
	return names[0], names[1]
}

// Returns the CSRF cookie and header names for the given namespace.
func csrfNames(namespace string, hostOnly bool) (string, string) {
	// HACK: gimlet/csrf has no namespace helper, so we create a throwaway
	// handler to get the names for now.
	// TODO: add `csrf.NewNamespace(namespace string) csrf.Namespace` to gimlet then use here.
	handler, err := csrf.NewTokenHandlerWithNamespace(0, "/", nil, nil, namespace)
	if err != nil {
		panic(err)
	}

	names := handler.(csrf.Namespacer).Namespace()
	if hostOnly {
		names.Cookie = "__Host-" + names.Cookie
	}
	return names.Cookie, names.Header
}

// The server uses host-only cookies everywhere except local HTTP development,
// where the __Host- cookie prefix is invalid.
func secureCSRFCookies(origin string) bool {
	parsed, err := url.Parse(origin)
	return err != nil || parsed.Scheme != "http" || !gimlet.IsLocalhost(parsed.Hostname())
}
