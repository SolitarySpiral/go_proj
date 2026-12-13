package contract

type RqWallGet struct {
	Domain    string
	Offset    string //0
	Count     string //10
	Extended  int
	StartFrom int
}

type RsWallGet struct {
	Response struct {
		Count int        `json:"count"`
		Items []WallItem `json:"items"`
	} `json:"response"`
}
