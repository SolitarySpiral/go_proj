package vk

import (
	"fmt"
	"net/url"
)

type ChanelsGetHistoryParams struct {
	ChannelId  string
	StartCmdId int
	Count      string
	Offset     string
}

type ChanelsGetHistoryResponse struct {
	Response struct {
		Count int `json:"count"`
		Items []struct {
			Cmid        int `json:"cmid"`
			Attachments []struct {
				Type  string `json:"type"`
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
				Video struct {
					Date    int    `json:"date"`
					ID      int    `json:"id"`
					OwnerID int    `json:"owner_id"`
					Type    string `json:"type"`
				} `json:"video"`
			} `json:"attachments"`
		} `json:"items"`
		Groups struct {
			Name string `json:"name"`
		} `json:"groups"`
	} `json:"response"`
}

func (c *Client) ChanelsGetHistory(params ChanelsGetHistoryParams) (*ChanelsGetHistoryResponse, error) {
	values := url.Values{}
	values.Set("channel_id", params.ChannelId)
	values.Set("start_cmid", fmt.Sprint(params.StartCmdId))
	values.Set("count", params.Count)
	values.Set("offset", params.Offset)

	var result ChanelsGetHistoryResponse
	if err := c.Call("POST", "channels.getHistory", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}

type ChanelsGetByIdParams struct {
	ChannelIds string
}

type ChanelsGetByIdResponse struct {
	Response struct {
		Count int `json:"count"`
		Items []struct {
			Chanel struct {
				Title string `json:"title"`
			} `json:"chanel"`
			LastMessage struct {
				Cmid int `json:"cmid"`
			} `json:"last_message"`
		} `json:"items"`
	} `json:"response"`
}

func (c *Client) ChanelsGetById(params ChanelsGetByIdParams) (*ChanelsGetByIdResponse, error) {
	values := url.Values{}
	values.Set("channel_ids", params.ChannelIds)
	values.Set("extended", "1")
	values.Set("fields", "id,first_name,first_name_gen,first_name_acc,first_name_ins,first_name_dat,last_name,last_name_gen,last_name_acc,last_name_ins,sex,has_photo,photo_id,photo_50,photo_100,photo_200,contact_name,occupation,bdate,city,screen_name,online_info,verified,blacklisted,blacklisted_by_me,language,can_call,can_write_private_message,can_send_friend_request,can_invite_to_chats,friend_status,followers_count,profile_type,contacts,employee_mark,employee_working_state,is_service_account,image_status,photo_base,educational_profile,edu_roles,is_followers_mode_on,name,type,members_count,member_status,is_closed,can_message,deactivated,activity,ban_info,is_messages_blocked,can_send_notify,can_post_donut,site,reposts_disabled,description,action_button,menu,role,unread_count,wall,can_manage,disallow_manage_reason,age_limits,warning_notification")

	var result ChanelsGetByIdResponse
	if err := c.Call("POST", "channels.getById", values, &result); err != nil { // важно: &result
		return nil, err
	}
	return &result, nil
}
