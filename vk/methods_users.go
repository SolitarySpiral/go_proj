package vk

import (
	"net/url"
)

// users.get
type UsersGetParams struct {
	User_Ids string
}
type UsersGetResponse struct {
	Response []struct {
		ID              int    `json:"id"`
		FirstName       string `json:"first_name"`
		LastName        string `json:"last_name"`
		CanAccessClosed bool   `json:"can_access_closed"`
		IsClosed        bool   `json:"is_closed"`
	} `json:"response"`
}

func (c *Client) UsersGet(params UsersGetParams) (*UsersGetResponse, error) {
	values := url.Values{}
	values.Set("user_ids", params.User_Ids)

	var result UsersGetResponse
	if err := c.Call("GET", "users.get", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}
