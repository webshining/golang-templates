package todos

type createRequest struct {
	Text string `json:"text"`
}

type updateRequest struct {
	Text *string `json:"text"`
	Done *bool   `json:"done"`
}
