package contract

type Attachment struct {
	Type  string    `json:"type"`
	Photo PhotoItem `json:"photo"`
	Video VideoItem `json:"video"`
}

type Sizes struct {
	Height int    `json:"height"`
	Type   string `json:"type"`
	Width  int    `json:"width"`
	URL    string `json:"url"`
	Src    string `json:"src"` //для альбома и урл и соус
}

type OrigPhoto struct {
	Type   string `json:"type"`
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type AlbumItem struct {
	ID               int    `json:"id"`
	OwnerID          int    `json:"owner_id"`
	Size             int    `json:"size"`
	Title            string `json:"title"`
	FeedDisabled     int    `json:"feed_disabled"`
	FeedHasPinned    int    `json:"feed_has_pinned"`
	CanDelete        bool   `json:"can_delete"`
	CanIncludeToFeed bool   `json:"can_include_to_feed"`
	IsLocked         bool   `json:"is_locked"`
	PrivacyView      struct {
		Category string `json:"category"`
	} `json:"privacy_view"`
	Sizes   []Sizes `json:"sizes"`
	ThumbID int     `json:"thumb_id"`
}

type PhotoItem struct {
	AlbumID      int       `json:"album_id"`
	Date         int       `json:"date"`
	ID           int       `json:"id"`
	OwnerID      int       `json:"owner_id"`
	Sizes        []Sizes   `json:"sizes"`
	PostId       int       `json:"post_id"`
	SquareCrop   string    `json:"square_crop"`
	Text         string    `json:"text"`
	WebViewToken string    `json:"web_view_token"`
	HasTags      bool      `json:"has_tags"`
	OrigPhoto    OrigPhoto `json:"orig_photo"`
	FeedPinned   bool      `json:"feed_pinned"` //для photogetFeed
}

type WallItem struct {
	Type        string       `json:"type"`
	Attachments []Attachment `json:"attachments"`
	Date        int          `json:"date"`
	ID          int          `json:"id"`
	OwnerID     int          `json:"owner_id"`
	Text        string       `json:"text"`
}

type VideoItem struct {
	ID                int    `json:"id"`
	OwnerID           int    `json:"owner_id"`
	Date              int64  `json:"date"`
	Title             string `json:"title"`
	Player            string `json:"player"`
	Type              string `json:"type"`
	ContentRestricted int    `json:"content_restricted"`
	Height            int    `json:"height"`
	Width             int    `json:"width"`
	Files             Files  `json:"files"`
	TrackCode         string `json:"track_code"`
	AccessKey         string `json:"access_key"`
}

type Files struct {
	Hls         string `json:"hls"`
	HlsOndemand string `json:"hls_ondemand"`
	External    string `json:"external"`
	Mp4_360     string `json:"mp4_360"`
	Mp4_480     string `json:"mp4_480"`
	Mp4_720     string `json:"mp4_720"`
	Mp4_1080    string `json:"mp4_1080"`
}

type User struct {
	Id                int    `json:"id"`
	FirstNameNom      string `json:"first_name_nom"`
	FirstNameGen      string `json:"first_name_gen"`
	FirstNameIns      string `json:"first_name_ins"`
	LastNameNom       string `json:"last_name_nom"`
	LastNameGen       string `json:"last_name_gen"`
	IsPhotoMapEnabled bool   `json:"is_photo_map_enabled"`
	ScreenName        string `json:"screen_name"`
	FirstName         string `json:"first_name"`
	LastName          string `json:"last_name"`
	CanAccessClosed   bool   `json:"can_access_closed"`
	IsClosed          bool   `json:"is_closed"`
}

type Group struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
