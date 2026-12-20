package gen

type ListThings200JSONResponse struct {
	Items []Thing `json:"items"`
}

type Thing struct {
	Title string   `json:"title"`
	Extra *Details `json:"extra"`
}

type Details struct {
	// The leak is two types deep, behind a pointer.
	Left int `json:"available"`
}

type ReadThing200JSONResponse Thing

type ReadThing401ApplicationProblemPlusJSONResponse struct {
	ProblemApplicationProblemPlusJSONResponse
}

type ProblemApplicationProblemPlusJSONResponse Problem

type Problem struct {
	Code string `json:"code"`
}
