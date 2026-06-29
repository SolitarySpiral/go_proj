package vk

import (
	"fmt"
	"net/url"
	"strconv"
)

type GroupsGetByIdParams struct {
	GroupId string
}
type GroupsGetByIdResponse struct {
	Response struct {
		Groups []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"groups"`
	} `json:"response"`
}

func (c *Client) GroupsGetById(params GroupsGetByIdParams) (*GroupsGetByIdResponse, error) {
	values := url.Values{}
	ownerID, err := strconv.Atoi(params.GroupId)
	if err != nil {
		return nil, err
	}
	values.Set("group_id", fmt.Sprint(ownerID*-1))

	var result GroupsGetByIdResponse
	if err := c.Call("GET", "groups.getById", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}
