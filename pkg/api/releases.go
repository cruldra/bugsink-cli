package api

import (
	"fmt"
	"net/url"
)

const releasesPath = "/api/canonical/0/releases/"

func (c *Client) ListReleases(projectID int, cursor string) (*PaginatedResponse[ReleaseList], error) {
	q := url.Values{}
	q.Set("project", fmt.Sprintf("%d", projectID))
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	var result PaginatedResponse[ReleaseList]
	if err := c.do("GET", releasesPath, q, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) CreateRelease(input *ReleaseCreate) (*ReleaseCreate, error) {
	var result ReleaseCreate
	if err := c.do("POST", releasesPath, nil, input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetRelease(id string) (*ReleaseDetail, error) {
	var result ReleaseDetail
	if err := c.do("GET", releasesPath+id+"/", nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
