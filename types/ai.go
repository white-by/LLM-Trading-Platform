package types

// ai chat
type ChatRequest struct {
	Question string `json:"question"`
}

type ChatResponse struct {
	Answer string `json:"answer"`
}

// ai描述
type GenerateDescReq struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	Content  string `json:"content"`
}
