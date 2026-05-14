package api

import (
	"fmt"
	"net/url"
)

const projectsPath = "/api/canonical/0/projects/"

func (c *Client) ListProjects(teamUUID, cursor string) (*PaginatedResponse[ProjectList], error) {
	q := url.Values{}
	if teamUUID != "" {
		q.Set("team", teamUUID)
	}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	var result PaginatedResponse[ProjectList]
	if err := c.do("GET", projectsPath, q, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) CreateProject(input *ProjectCreateUpdate) (*ProjectCreateUpdate, error) {
	var result ProjectCreateUpdate
	if err := c.do("POST", projectsPath, nil, input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetProject(id int) (*ProjectDetail, error) {
	var result ProjectDetail
	if err := c.do("GET", projectsPath+fmt.Sprintf("%d/", id), nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) UpdateProject(id int, input *PatchedProjectCreateUpdate) (*ProjectCreateUpdate, error) {
	var result ProjectCreateUpdate
	if err := c.do("PATCH", projectsPath+fmt.Sprintf("%d/", id), nil, input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
