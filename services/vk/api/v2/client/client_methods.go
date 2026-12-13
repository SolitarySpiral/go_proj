package client

import (
	"fmt"
	api "go_proj/services/vk/api/v2/contract"
	"net/url"
	"strconv"
)

func (c *Client) ChannelsGetByID(params api.RqChannelsGetByID) (*api.RsChannelsGetByID, error) {
	values := url.Values{}
	values.Set("channel_ids", params.ChannelIDs)
	values.Set("extended", "1")

	var result api.RsChannelsGetByID
	if err := c.Call("channels.getById", values, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) ChannelsGetHistory(params api.RqChannelsGetHistory) (*api.RsChannelsGetHistory, error) {
	values := url.Values{}
	values.Set("channel_id", params.ChannelID)
	values.Set("count", "20")
	if params.StartCmid != 0 {
		values.Set("start_cmid", fmt.Sprint(params.StartCmid))
	}
	if params.Offset != 0 {
		values.Set("offset", fmt.Sprint(params.Offset))
	}
	values.Set("extended", "1")

	var result api.RsChannelsGetHistory
	if err := c.Call("channels.getHistory", values, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) PhotosGet(params api.RqPhotosGet) (*api.RsPhotosGet, error) {
	values := url.Values{}
	values.Set("owner_id", params.OwnerID)
	values.Set("album_id", params.AlbumID)
	values.Set("photo_sizes", params.PhotoSizes)
	values.Set("offset", params.Offset)
	values.Set("count", params.Count)
	values.Set("rev", params.Rev)

	var result api.RsPhotosGet
	if err := c.Call("photos.get", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}

func (c *Client) PhotosGetAll(params api.RqPhotosGet) (*api.RsPhotosGet, error) {
	values := url.Values{}
	values.Set("owner_id", params.OwnerID)
	values.Set("photo_sizes", params.PhotoSizes)
	values.Set("offset", params.Offset)
	values.Set("count", params.Count)

	var result api.RsPhotosGet
	if err := c.Call("photos.getAll", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}

func (c *Client) PhotosGetAlbums(params api.RqPhotosGetAlbums) (*api.RsPhotosGetAlbums, error) {
	values := url.Values{}
	values.Set("owner_id", params.OwnerID)
	values.Set("need_system", params.NeedSystem)

	var result api.RsPhotosGetAlbums
	if err := c.Call("photos.getAlbums", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}

func (c *Client) VideoGet(params api.RqVideoGet) (*api.RsVideoGet, error) {
	values := url.Values{}
	values.Set("videos", params.Videos)

	var result api.RsVideoGet
	if err := c.Call("video.get", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}

func (c *Client) ShortVideoGetDownloadUrl(params api.RqShortVideoGetDownloadUrl) (*api.RsShortVideoGetDownloadUrl, error) {
	values := url.Values{}
	values.Set("owner_id", params.OwnerID)
	values.Set("video_id", params.VideoId)
	values.Set("quality", params.Quality)

	var result api.RsShortVideoGetDownloadUrl
	if err := c.Call("shortVideo.getDownloadUrl", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetShortVideoURL(ownerID, videoID string) (string, error) {
	resp, err := c.ShortVideoGetDownloadUrl(api.RqShortVideoGetDownloadUrl{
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

func (c *Client) GetURLVideo(params api.GetURLVideoParams) (string, error) {
	if params.Attachmenttype == "short_video" {
		return c.GetShortVideoURL(params.Ownerid, params.Videoid)
	}
	videoparam := fmt.Sprint(params.Ownerid) + "_" + fmt.Sprint(params.Videoid) + "_" + fmt.Sprint(params.AccessKey)
	//fmt.Printf("параметры к получению видео: %s\n", videoparam)
	resp, err := c.VideoGet(api.RqVideoGet{
		Ownerid:   params.Ownerid,
		Videos:    videoparam,
		TrackCode: params.TrackCode,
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

func (c *Client) GroupsGetById(params api.RqGroupsGetById) (*api.RsGroupsGetById, error) {
	values := url.Values{}
	ownerID, err := strconv.Atoi(params.GroupIds)
	if err != nil {
		return nil, err
	}
	values.Set("group_ids", fmt.Sprint(ownerID*-1))

	var result api.RsGroupsGetById
	if err := c.Call("groups.getById", values, &result); err != nil { // важно: &result
		fmt.Println("сломались на получении группы", values)
		return nil, err
	}
	return &result, nil
}

func (c *Client) GroupsGetUserAgeConfirmationStatus(params api.RqGroupsGetUserAgeConfirmationStatus) (*api.RsGroupsGetUserAgeConfirmationStatus, error) {
	values := url.Values{}
	ownerID, err := strconv.Atoi(params.GroupId)
	if err != nil {
		return nil, err
	}
	values.Set("group_id", fmt.Sprint(ownerID*-1))

	var result api.RsGroupsGetUserAgeConfirmationStatus
	if err := c.Call("groups.getUserAgeConfirmationStatus", values, &result); err != nil { // важно: &result
		fmt.Println("Не удалось получить статус группы подтверждения возраста", values)
		return nil, err
	}
	return &result, nil
}

func (c *Client) UsersGet(params api.RqUsersGet) (*api.RsUsersGet, error) {
	values := url.Values{}
	values.Set("user_ids", params.Userids)

	var result api.RsUsersGet
	if err := c.Call("users.get", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}

func (c *Client) MessagesGetHistoryAttachments(params api.RqMessagesGetHistoryAttachments) (*api.RsMessagesGetHistoryAttachments, error) {
	values := url.Values{}
	values.Set("peer_id", params.PeerId)
	values.Set("media_type", params.MediaType)
	values.Set("start_from", params.StartFrom)
	values.Set("count", params.Count)

	var result api.RsMessagesGetHistoryAttachments
	if err := c.Call("messages.getHistoryAttachments", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}

func (c *Client) WallGet(params api.RqWallGet) (*api.RsWallGet, error) {
	values := url.Values{}
	values.Set("extended", "1")
	values.Set("fields", "photo_100,photo_200,photo_base,screen_name,verified,image_status,")
	values.Set("domain", params.Domain)
	values.Set("count", params.Count)
	values.Set("offset", params.Offset)
	values.Set("start_from", fmt.Sprint(params.StartFrom))

	var result api.RsWallGet
	if err := c.Call("wall.get", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}
