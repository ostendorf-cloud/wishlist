package gen

type ListCommentsThings200JSONResponse struct {
	Items []Comment `json:"items"`
}

type Comment struct {
	Body string `json:"body"`
	// The name of a guest in an owner response.
	Name string `json:"guest_name"`
}
