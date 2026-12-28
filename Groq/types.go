package groq

var (
	groqEndPoint string = "var https://api.groq.com/openai/v1/chat/completions"
)

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type completionRequest struct {
	Model    string    `json:"model"`
	Messages []message `json:"messages"`
	Stream   bool      `json:"stream"`
}
type completionResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Message      message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
} //careful here always be careful with pascal casing --> as if its a capital type then other packages can accesss
//needs the "attributes" to be caps to allow for marshalling and unmarshalling
