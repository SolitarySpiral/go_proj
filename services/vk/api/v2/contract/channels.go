package contract

type RqChannelsGetByID struct {
	ChannelIDs string // через запятую: "-123,-456"
	Extended   string // "1" или ""
}

type RqChannelsGetHistory struct {
	ChannelID string
	StartCmid int // курсор: cmid, от которого листать
	Count     int
	Offset    int
	Extended  string
}

type RsChannelsGetHistory struct {
	Response struct {
		Count int              `json:"count"`
		Items []channelMessage `json:"items"`
	} `json:"response"`
}

type RsChannelsGetByID struct {
	Response struct {
		Items []channelItem `json:"items"`
	} `json:"response"`
}
type channelItem struct {
	Channel     channel        `json:"channel"`
	LastMessage channelMessage `json:"last_message"`
}
type channel struct {
	ChannelID int    `json:"channel_id"`
	Title     string `json:"title"`
	PhotoBase string `json:"photo_base"`
}

type channelMessage struct {
	ChannelID   int          `json:"channel_id"`
	Cmid        int          `json:"cmid"`
	Time        int          `json:"time"`
	Text        string       `json:"text"`
	Attachments []Attachment `json:"attachments"`
}
