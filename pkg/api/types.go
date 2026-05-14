package api

// 通用分页结构
type PaginatedResponse[T any] struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []T     `json:"results"`
}

// Event 相关
type EventList struct {
	ID          string `json:"id"`
	IngestedAt  string `json:"ingested_at"`
	DigestedAt  string `json:"digested_at"`
	Issue       string `json:"issue"`
	Grouping    int    `json:"grouping"`
	EventID     string `json:"event_id"`
	Project     int    `json:"project"`
	Timestamp   string `json:"timestamp"`
	DigestOrder int64  `json:"digest_order"`
}

type EventDetail struct {
	EventList
	Data        interface{} `json:"data"`
	StackTraceMD string     `json:"stacktrace_md"`
}

// Issue
type Issue struct {
	ID                    string  `json:"id"`
	Project               int     `json:"project"`
	DigestOrder           int64   `json:"digest_order"`
	LastSeen              string  `json:"last_seen"`
	FirstSeen             string  `json:"first_seen"`
	DigestedEventCount    int64   `json:"digested_event_count"`
	StoredEventCount      int64   `json:"stored_event_count"`
	CalculatedType        string  `json:"calculated_type,omitempty"`
	CalculatedValue       string  `json:"calculated_value,omitempty"`
	Transaction           string  `json:"transaction,omitempty"`
	IsResolved            bool    `json:"is_resolved"`
	IsResolvedByNextRelease bool  `json:"is_resolved_by_next_release"`
	IsMuted               bool    `json:"is_muted"`
}

// Project 相关
type ProjectVisibilityEnum string

const (
	ProjectVisibilityJoinable     ProjectVisibilityEnum = "joinable"
	ProjectVisibilityDiscoverable ProjectVisibilityEnum = "discoverable"
	ProjectVisibilityTeamMembers  ProjectVisibilityEnum = "team_members"
)

type ProjectList struct {
	ID                   int                    `json:"id"`
	Team                 *string                `json:"team"`
	Name                 string                 `json:"name"`
	Slug                 string                 `json:"slug"`
	DSN                  string                 `json:"dsn"`
	DigestedEventCount   int                    `json:"digested_event_count"`
	StoredEventCount     int                    `json:"stored_event_count"`
	AlertOnNewIssue      bool                   `json:"alert_on_new_issue"`
	AlertOnRegression    bool                   `json:"alert_on_regression"`
	AlertOnUnmute        bool                   `json:"alert_on_unmute"`
	Visibility           ProjectVisibilityEnum  `json:"visibility"`
	RetentionMaxEventCount int64                `json:"retention_max_event_count"`
}

type ProjectDetail struct {
	ProjectList
}

type ProjectCreateUpdate struct {
	ID                   string                 `json:"id"`
	Team                 string                 `json:"team"`
	Name                 string                 `json:"name"`
	Visibility           ProjectVisibilityEnum  `json:"visibility,omitempty"`
	AlertOnNewIssue      *bool                  `json:"alert_on_new_issue,omitempty"`
	AlertOnRegression    *bool                  `json:"alert_on_regression,omitempty"`
	AlertOnUnmute        *bool                  `json:"alert_on_unmute,omitempty"`
	RetentionMaxEventCount *int64               `json:"retention_max_event_count,omitempty"`
}

type PatchedProjectCreateUpdate struct {
	Team                 *string                `json:"team,omitempty"`
	Name                 *string                `json:"name,omitempty"`
	Visibility           *ProjectVisibilityEnum `json:"visibility,omitempty"`
	AlertOnNewIssue      *bool                  `json:"alert_on_new_issue,omitempty"`
	AlertOnRegression    *bool                  `json:"alert_on_regression,omitempty"`
	AlertOnUnmute        *bool                  `json:"alert_on_unmute,omitempty"`
	RetentionMaxEventCount *int64               `json:"retention_max_event_count,omitempty"`
}

// Release 相关
type ReleaseList struct {
	ID           string `json:"id"`
	Project      int    `json:"project"`
	Version      string `json:"version"`
	DateReleased string `json:"date_released,omitempty"`
}

type ReleaseDetail struct {
	ID           string `json:"id"`
	Project      int    `json:"project"`
	Version      string `json:"version"`
	DateReleased string `json:"date_released,omitempty"`
	Semver       string `json:"semver"`
	IsSemver     bool   `json:"is_semver"`
	SortEpoch    int    `json:"sort_epoch"`
}

type ReleaseCreate struct {
	Project   int    `json:"project"`
	Version   string `json:"version"`
	Timestamp string `json:"timestamp,omitempty"`
}

// Team 相关
type TeamVisibilityEnum string

const (
	TeamVisibilityJoinable     TeamVisibilityEnum = "joinable"
	TeamVisibilityDiscoverable TeamVisibilityEnum = "discoverable"
	TeamVisibilityHidden       TeamVisibilityEnum = "hidden"
)

type TeamList struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Visibility TeamVisibilityEnum `json:"visibility"`
}

type TeamDetail struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Visibility TeamVisibilityEnum `json:"visibility"`
}

type TeamCreateUpdate struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Visibility TeamVisibilityEnum `json:"visibility,omitempty"`
}

type PatchedTeamCreateUpdate struct {
	Name       *string             `json:"name,omitempty"`
	Visibility *TeamVisibilityEnum `json:"visibility,omitempty"`
}
