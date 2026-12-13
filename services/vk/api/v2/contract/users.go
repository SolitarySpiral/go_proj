package contract

type RqUsersGet struct {
	Fields  string
	Userids string
}

type RsUsersGet struct {
	Response []User `json:"response"`
}
