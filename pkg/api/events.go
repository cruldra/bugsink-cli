package api

import "net/url"

const eventsPath = "/api/canonical/0/events/"

func (c *Client) ListEvents(issueUUID, order, cursor string) (*PaginatedResponse[EventList], error) {
	q := url.Values{}
	q.Set("issue", issueUUID)
	if order != "" {
		q.Set("order", order)
	}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	var result PaginatedResponse[EventList]
	if err := c.do("GET", eventsPath, q, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetEvent(id string) (*EventDetail, error) {
	var result EventDetail
	if err := c.do("GET", eventsPath+id+"/", nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetEventStacktrace(id string) (string, error) {
	data, err := c.doRaw("GET", eventsPath+id+"/stacktrace/", nil, nil)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
