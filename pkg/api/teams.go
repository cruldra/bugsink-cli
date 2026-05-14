package api

import (
	"net/url"
)

const teamsPath = "/api/canonical/0/teams/"

func (c *Client) ListTeams(cursor string) (*PaginatedResponse[TeamList], error) {
	q := url.Values{}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	var result PaginatedResponse[TeamList]
	if err := c.do("GET", teamsPath, q, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) CreateTeam(input *TeamCreateUpdate) (*TeamCreateUpdate, error) {
	var result TeamCreateUpdate
	if err := c.do("POST", teamsPath, nil, input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetTeam(id string) (*TeamDetail, error) {
	var result TeamDetail
	if err := c.do("GET", teamsPath+id+"/", nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) UpdateTeam(id string, input *PatchedTeamCreateUpdate) (*TeamCreateUpdate, error) {
	var result TeamCreateUpdate
	if err := c.do("PATCH", teamsPath+id+"/", nil, input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
