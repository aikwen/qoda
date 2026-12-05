package workspace

type CardSummary struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	NoteCount int    `json:"noteCount"`
}

type NoteSummary struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Card struct {
	ID    string        `json:"id"`
	Title string        `json:"title"`
	Notes []NoteSummary `json:"notes"`
}

// Note 是前端阅读区所需的完整内容。
// HTML 由 AsciiDoc 渲染器生成，CSS 来自 workspace/styles/index.css。
type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	HTML  string `json:"html"`
	CSS   string `json:"css"`
}
