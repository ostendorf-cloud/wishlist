package gen

type ListThings200JSONResponse struct {
	Items []Thing `json:"items"`
}

type Thing struct {
	Title string `json:"title"`
	Count int    `json:"wish_count"`
}

type ListThings401ApplicationProblemPlusJSONResponse struct {
	ProblemApplicationProblemPlusJSONResponse
}

type ProblemApplicationProblemPlusJSONResponse Problem

type Problem struct {
	Code string `json:"code"`
}
