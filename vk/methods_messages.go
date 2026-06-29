package vk

import "net/url"

type MessagesGetHistoryAttachmentsParams struct {
	MediaType string //Доступные значения:photo — фотографии;video — видеозаписи;audio — аудиозаписи;
	PeerId    string
	StartFrom string
	Count     string
}
type MessagesGetHistoryAttachmentsResponse struct {
	Response struct {
		Count int `json:"count"`
		Items []struct {
			Attachment struct {
				Photo struct {
					ID        string `json:"id"`
					AlbumID   string `json:"album_id"`
					OwnerID   string `json:"owner_id"`
					Date      int    `json:"date"`
					OrigPhoto struct {
						Type   string `json:"type"`
						URL    string `json:"url"`
						Width  int    `json:"width"`
						Height int    `json:"height"`
					} `json:"orig_photo"`
				} `json:"photo"`
				Type string `json:"type"`
			} `json:"attachment"`
		} `json:"items"`
		NextFrom string `json:"next_from"`
		Groups   []struct {
			Name string `json:"name"`
		} `json:"groups"`
		Profiles []struct {
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
		} `json:"profiles"`
	} `json:"response"`
}

func (c *Client) MessagesGetHistoryAttachments(params MessagesGetHistoryAttachmentsParams) (*MessagesGetHistoryAttachmentsResponse, error) {
	values := url.Values{}
	values.Set("peer_id", params.PeerId)
	values.Set("media_type", params.MediaType)
	values.Set("start_from", params.StartFrom)
	values.Set("count", params.Count)

	var result MessagesGetHistoryAttachmentsResponse
	if err := c.Call("GET", "messages.getHistoryAttachments", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}
