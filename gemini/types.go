package gemini

type Request struct{
	Contents []message `json:"contents"`
	GenerationConfig generationConfig `json:"generationConfig"`
}
type message struct{
	Role string `json:"role"`
	Parts []text `json:"parts"`
}
type text struct{
	TextContent string `json:"text"`
}
type generationConfig struct{
	Temperature *float32 `json:"temperature,omitempty"`
	MaxOutPutToken *uint `json:"maxOutputTokens,omitempty"`
	TopP *float32 `json:"topP,omitempty"`
}


