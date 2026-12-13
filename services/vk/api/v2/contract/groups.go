package contract

type RqGroupsGetById struct {
	GroupIds string
}
type RsGroupsGetById struct {
	Response struct {
		Groups []Group `json:"groups"`
	} `json:"response"`
}

type RqGroupsGetUserAgeConfirmationStatus struct {
	GroupId string
}
type RsGroupsGetUserAgeConfirmationStatus struct {
	Response struct {
		IsAgeConfirmRequired bool `json:"is_age_confirm_required"`
		IsAgeConfirmed       bool `json:"is_age_confirmed"`
	} `json:"response"`
}
