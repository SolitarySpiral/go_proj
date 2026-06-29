package vk

import (
	"fmt"
	"net/url"
)

// video.get
type VideoGetParams struct {
	Videos string //owner_id + _ + id
}
type VideoGetResponse struct {
	Response struct {
		Count int `json:"count"`
		Items []struct {
			ID                int    `json:"id"`
			OwnerID           int    `json:"owner_id"`
			Date              int    `json:"date"`
			Title             string `json:"title"`
			Player            string `json:"player"`
			Type              string `json:"type"`
			ContentRestricted int    `json:"content_restricted"`
			Height            int    `json:"height"`
			Width             int    `json:"width"`
			Files             struct {
				Hls         string `json:"hls"`
				HlsOndemand string `json:"hls_ondemand"`
				External    string `json:"external"`
				Mp4_360     string `json:"mp4_360"`
				Mp4_480     string `json:"mp4_480"`
				Mp4_720     string `json:"mp4_720"`
				Mp4_1080    string `json:"mp4_1080"`
			} `json:"files"`
		} `json:"items"`
	} `json:"response"`
}

func (c *Client) VideoGet(params VideoGetParams) (*VideoGetResponse, error) {
	values := url.Values{}
	values.Set("videos", params.Videos)

	var result VideoGetResponse
	if err := c.Call("GET", "video.get", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}

// ShortVideoGetDownloadUrl
type ShortVideoGetDownloadUrlParams struct {
	OwnerID string
	VideoId string
	Quality string
}
type ShortVideoGetDownloadUrlResponse struct {
	Response struct {
		DownloadUrl string `json:"download_url"`
		IsMuted     bool   `json:"is_muted"`
	} `json:"response"`
}

func (c *Client) ShortVideoGetDownloadUrl(params ShortVideoGetDownloadUrlParams) (*ShortVideoGetDownloadUrlResponse, error) {
	values := url.Values{}
	values.Set("owner_id", params.OwnerID)
	values.Set("video_id", params.VideoId)
	values.Set("quality", params.Quality)

	var result ShortVideoGetDownloadUrlResponse
	if err := c.Call("POST", "shortVideo.getDownloadUrl", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}

type GetURLVideoParams struct {
	Attachmenttype string
	Ownerid        string
	Videoid        string
}

func (c *Client) GetShortVideoURL(ownerID, videoID string) (string, error) {
	resp, err := c.ShortVideoGetDownloadUrl(ShortVideoGetDownloadUrlParams{
		OwnerID: ownerID,
		VideoId: videoID,
	})
	switch {
	case err != nil, resp == nil:
		return "", fmt.Errorf("ошибка получения short video: %v", err)
	case resp.Response.DownloadUrl == "":
		return "", fmt.Errorf("short video не найдено")
	default:
		return resp.Response.DownloadUrl, nil
	}
}

func (c *Client) GetURLVideo(params GetURLVideoParams) (string, error) {
	if params.Attachmenttype == "short_video" {
		return c.GetShortVideoURL(params.Ownerid, params.Videoid)
	}
	videoparam := fmt.Sprint(params.Ownerid) + "_" + fmt.Sprint(params.Videoid)
	//fmt.Printf("параметры к получению видео: %s\n", videoparam)
	resp, err := c.VideoGet(VideoGetParams{
		Videos: videoparam,
	})

	switch {
	case err != nil, resp == nil:
		return "", fmt.Errorf("Ошибка при получении ответа от vk(%s): %v %+v", videoparam, err, resp)
	case resp.Response.Count == 0:
		return "", fmt.Errorf("Ошибка при получении ответа от vk(не найдено)(%s): %+v", videoparam, resp)
	case len(resp.Response.Items) == 0:
		return "", fmt.Errorf("Ошибка при получении ответа от vk(не найдено)(%s): %+v", videoparam, resp)
	case resp.Response.Items[0].ContentRestricted == 1:
		return "", fmt.Errorf("Ошибка при получении ответа от vk(недоступно)(%s): %+v", videoparam, resp)
	}
	files := resp.Response.Items[0].Files

	switch {
	case files.Hls != "":
		return files.Hls, nil
	case files.HlsOndemand != "":
		return files.HlsOndemand, nil
	case files.External != "":
		return files.External, nil
	case files.Mp4_1080 != "":
		return files.Mp4_1080, nil
	case files.Mp4_720 != "":
		return files.Mp4_720, nil
	case files.Mp4_480 != "":
		return files.Mp4_480, nil
	case files.Mp4_360 != "":
		return files.Mp4_360, nil
	case resp.Response.Items[0].Player != "":
		return resp.Response.Items[0].Player, nil
	case resp.Response.Items[0].Type == "short_video":
		return c.GetShortVideoURL(params.Ownerid, params.Videoid)
	default:
		return "", fmt.Errorf("нет доступных форматов видео %+v", resp)
	}
}
