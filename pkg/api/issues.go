package api

import (
	"fmt"
	"net/url"
)

const issuesPath = "/api/canonical/0/issues/"

func (c *Client) ListIssues(projectID int, order, sort, cursor string) (*PaginatedResponse[Issue], error) {
	q := url.Values{}
	q.Set("project", fmt.Sprintf("%d", projectID))
	if order != "" {
		q.Set("order", order)
	}
	if sort != "" {
		q.Set("sort", sort)
	}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	var result PaginatedResponse[Issue]
	if err := c.do("GET", issuesPath, q, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetIssue(id string) (*Issue, error) {
	var result Issue
	if err := c.do("GET", issuesPath+id+"/", nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) DeleteIssue(id string) error {
	return c.do("DELETE", issuesPath+id+"/", nil, nil, nil)
}

func (c *Client) ResolveIssue(id string) (*Issue, error) {
	var result Issue
	if err := c.do("POST", issuesPath+id+"/resolve/", nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
