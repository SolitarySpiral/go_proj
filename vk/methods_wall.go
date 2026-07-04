package vk

import (
	"net/url"
)

// photos.get
type WallGetParams struct {
	Domain string
	Offset string
	Count  string //max 100
}

type WallGetResponse struct {
	Response struct {
		Count int `json:"count"`
		Items []struct {
			Date        int64 `json:"date"`
			Attachments []struct {
				Type  string `json:"type"`
				Video struct {
					Date    int64  `json:"date"`
					ID      int    `json:"id"`
					OwnerID int    `json:"owner_id"`
					Type    string `json:"type"`
				} `json:"video"`
				Photo struct {
					Date      int64 `json:"date"`
					ID        int   `json:"id"`
					OwnerID   int   `json:"owner_id"`
					OrigPhoto struct {
						Type   string `json:"type"`
						URL    string `json:"url"`
						Width  int    `json:"width"`
						Height int    `json:"height"`
					} `json:"orig_photo"`
				} `json:"photo"`
			} `json:"attachments"`
		} `json:"items"`
	} `json:"response"`
}

func (c *Client) WallGet(params WallGetParams) (*WallGetResponse, error) {
	values := url.Values{}
	values.Set("domain", params.Domain)
	values.Set("count", params.Count)
	values.Set("offset", params.Offset)

	var result WallGetResponse
	if err := c.Call("GET", "wall.get", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}
