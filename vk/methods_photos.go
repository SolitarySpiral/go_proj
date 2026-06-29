package vk

import "net/url"

//photos.get
type PhotosGetParams struct {
	OwnerID    string
	AlbumID    string //saved, wall, profile
	PhotoSizes string //0 1
	Offset     string
	Count      string
}

type PhotosGetResponse struct {
	Response struct {
		Count int `json:"count"`
		Items []struct {
			ID        int `json:"id"`
			AlbumID   int `json:"album_id"`
			OwnerID   int `json:"owner_id"`
			OrigPhoto struct {
				Type   string `json:"type"`
				URL    string `json:"url"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
			} `json:"orig_photo"`
			Sizes []struct {
				Type   string `json:"type"`
				URL    string `json:"url"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
			} `json:"sizes"`
			Text         string `json:"text"`
			Date         int    `json:"date"`
			WebViewToken string `json:"web_view_token"`
			HasTags      bool   `json:"has_tags"`
		} `json:"items"`
	} `json:"response"`
}

func (c *Client) PhotosGet(params PhotosGetParams) (*PhotosGetResponse, error) {
	values := url.Values{}
	values.Set("owner_id", params.OwnerID)
	values.Set("album_id", params.AlbumID)
	values.Set("photo_sizes", params.PhotoSizes)
	values.Set("offset", params.Offset)
	values.Set("count", params.Count)

	var result PhotosGetResponse
	if err := c.Call("GET", "photos.get", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}

func (c *Client) PhotosGetAll(params PhotosGetParams) (*PhotosGetResponse, error) {
	values := url.Values{}
	values.Set("owner_id", params.OwnerID)
	values.Set("photo_sizes", params.PhotoSizes)
	values.Set("offset", params.Offset)
	values.Set("count", params.Count)

	var result PhotosGetResponse
	if err := c.Call("GET", "photos.getAll", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}

//photos.getAlbums
type PhotosGetAlbumsParams struct {
	OwnerID    string
	NeedSystem string
}

type PhotosGetAlbumsResponse struct {
	Response struct {
		Count int `json:"count"`
		Items []struct {
			ID      int    `json:"id"`
			AlbumID int    `json:"album_id"`
			OwnerID int    `json:"owner_id"`
			Size    int    `json:"size"` //количество фотографий в альбоме
			Title   string `json:"title"`
		} `json:"items"`
	} `json:"response"`
}

func (c *Client) PhotosGetAlbums(params PhotosGetAlbumsParams) (*PhotosGetAlbumsResponse, error) {
	values := url.Values{}
	values.Set("owner_id", params.OwnerID)
	values.Set("need_system", params.NeedSystem)

	var result PhotosGetAlbumsResponse
	if err := c.Call("GET", "photos.getAlbums", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}
