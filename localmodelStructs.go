package main
type sendToLocalModel struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}
type OllamaResult struct {
	Result string `json:"response"`
}
