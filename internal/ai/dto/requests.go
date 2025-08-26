package dto

type CopywriterRequest struct {
	Topic    string   `json:"topic" binding:"required"`
	Tones    []string `json:"tones"`
	Variants int      `json:"variants"`
}

type CopywriterResponse struct {
	Variations []string `json:"variations"`
	Scores     []string `json:"scores"`
}

type BlogRequest struct {
	Keywords []string `json:"keywords" binding:"required"`
	Outline  string   `json:"outline"`
}

type BlogResponse struct {
	Markdown string `json:"markdown"`
	SEOScore string `json:"seo_score"`
}

type ImagePromptRequest struct {
	Idea   string   `json:"idea" binding:"required"`
	Styles []string `json:"styles"`
}

type ImagePromptResponse struct {
	Prompts []string `json:"prompts"`
}

type SlidesRequest struct {
	Topic     string `json:"topic" binding:"required"`
	NumSlides int    `json:"num_slides"`
	Theme     string `json:"theme"`
}

type SlidesResponse struct {
	Slides []struct {
		Title   string   `json:"title"`
		Bullets []string `json:"bullets"`
		Notes   string   `json:"notes"`
	} `json:"slides"`
}

type QARequest struct {
	Question string `json:"question" binding:"required"`
	Context  string `json:"context"`
}

type QAResponse struct {
	Answer    string   `json:"answer"`
	Citations []string `json:"citations"`
}
