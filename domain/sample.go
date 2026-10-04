package domain

type SampleServiceDomain struct {
	IsErrorResponse bool
}

type Sample struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
