package gitlab

import (
	"errors"
	"net/http"
)

// parse errors
var (
	ErrEventNotSpecifiedToParse      = errors.New("no Event specified to parse")
	ErrInvalidHTTPMethod             = errors.New("invalid HTTP Method")
	ErrMissingGitLabEventHeader      = errors.New("missing X-Gitlab-Event Header")
	ErrGitLabTokenVerificationFailed = errors.New("X-Gitlab-Token validation failed")
	ErrEventNotFound                 = errors.New("event not defined to be parsed")
	ErrParsingPayload                = errors.New("error parsing payload")
	ErrParsingSystemPayload          = errors.New("error parsing system payload")
	// ErrHMACVerificationFailed    = errors.New("HMAC verification failed")
)

// GitLab hook types
const (
	PushEvents                Event  = "Push Hook"
	TagEvents                 Event  = "Tag Push Hook"
	IssuesEvents              Event  = "Issue Hook"
	ConfidentialIssuesEvents  Event  = "Confidential Issue Hook"
	CommentEvents             Event  = "Note Hook"
	ConfidentialCommentEvents Event  = "Confidential Note Hook"
	MergeRequestEvents        Event  = "Merge Request Hook"
	WikiPageEvents            Event  = "Wiki Page Hook"
	PipelineEvents            Event  = "Pipeline Hook"
	BuildEvents               Event  = "Build Hook"
	JobEvents                 Event  = "Job Hook"
	DeploymentEvents          Event  = "Deployment Hook"
	ReleaseEvents             Event  = "Release Hook"
	SystemHookEvents          Event  = "System Hook"
	objectPush                string = "push"
	objectTag                 string = "tag_push"
	objectMergeRequest        string = "merge_request"
	objectBuild               string = "build"
	eventProjectCreate        string = "project_create"
	eventProjectDestroy       string = "project_destroy"
	eventProjectRename        string = "project_rename"
	eventProjectTransfer      string = "project_transfer"
	eventProjectUpdate        string = "project_update"
	eventUserAddToTeam        string = "user_add_to_team"
	eventUserRemoveFromTeam   string = "user_remove_from_team"
	eventUserUpdateForTeam    string = "user_update_for_team"
	eventUserCreate           string = "user_create"
	eventUserDestroy          string = "user_destroy"
	eventUserFailedLogin      string = "user_failed_login"
	eventUserRename           string = "user_rename"
	eventKeyCreate            string = "key_create"
	eventKeyDestroy           string = "key_destroy"
	eventGroupCreate          string = "group_create"
	eventGroupDestroy         string = "group_destroy"
	eventGroupRename          string = "group_rename"
	eventUserAddToGroup       string = "user_add_to_group"
	eventUserRemoveFromGroup  string = "user_remove_from_group"
	eventUserUpdateForGroup   string = "user_update_for_group"
)

// Option is a configuration option for the webhook
type Option func(*Webhook) error

// Options is a namespace var for configuration options
var Options = WebhookOptions{}

// WebhookOptions is a namespace for configuration option methods
type WebhookOptions struct{}

// Secret registers the GitLab secret
func (WebhookOptions) Secret(secret string) Option { _ = "STUB: not implemented"; return *new(Option) }

// already convert here to prevent timing attack (conversion depends on secret)

// Webhook instance contains all methods needed to process events
type Webhook struct {
	secretHash []byte
}

// Event defines a GitLab hook event type by the X-Gitlab-Event Header
type Event string

// New creates and returns a WebHook instance denoted by the Provider type
func New(options ...Option) (*Webhook, error) { _ = "STUB: not implemented"; return nil, nil }

// Parse verifies and parses the events specified and returns the payload object or an error
func (hook Webhook) Parse(r *http.Request, events ...Event) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// If we have a Secret set, we should check in constant time

func eventParsing(gitLabEvent Event, events []Event, payload []byte) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// event not defined to be parsed
