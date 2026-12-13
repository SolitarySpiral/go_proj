package contract

type RqMessagesGetHistoryAttachments struct {
	MediaType string //Доступные значения:photo — фотографии;video — видеозаписи;audio — аудиозаписи;
	PeerId    string
	StartFrom string
	Count     string
}
type RsMessagesGetHistoryAttachments struct {
	Response struct {
		Count int `json:"count"`
		Items []struct {
			Attachment Attachment `json:"attachment"`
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
