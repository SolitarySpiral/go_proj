package contract

type RqPhotosGet struct {
	OwnerID    string
	AlbumID    string
	Count      string
	PhotoSizes string
	Rev        string
	Offset     string
}

type RsPhotosGet struct {
	Response struct {
		Count int         `json:"count"`
		Items []PhotoItem `json:"items"`
	} `json:"response"`
}

type RqPhotosGetAlbums struct {
	OwnerID    string
	Count      string
	PhotoSizes string
	NeedSystem string
	NeedCovers string
}

type RsPhotosGetAlbums struct {
	Response struct {
		Count int         `json:"count"`
		Items []AlbumItem `json:"items"`
	} `json:"response"`
}

type RqPhotoFeedGet struct {
	OwnerID    string
	Count      string
	PhotoSizes string
}
