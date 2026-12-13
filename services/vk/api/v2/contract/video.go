package contract

type RqShortVideoGetDownloadUrl struct {
	OwnerID string
	VideoId string
	Quality string
}

type RsShortVideoGetDownloadUrl struct {
	Response struct {
		DownloadUrl string `json:"download_url"`
		IsMuted     bool   `json:"is_muted"`
	} `json:"response"`
}

type RqVideoGet struct {
	Ownerid   string
	Videos    string //owner_id + _ + id + _ + AccessKey
	TrackCode string
}

type RsVideoGet struct {
	Response struct {
		Count int         `json:"count"`
		Items []VideoItem `json:"items"`
	} `json:"response"`
}

type GetURLVideoParams struct {
	Attachmenttype string
	Ownerid        string
	Videoid        string
	TrackCode      string
	AccessKey      string
}
