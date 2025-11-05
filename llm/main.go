package main

import (
	"context"
	"fmt"
	"log"
	"os"

	openai "github.com/openai/openai-go/v2"
)

// main acts as the conductor of our small symphony — orchestrating a dialogue with OpenAI.
func main() {
	client := openai.NewClient(os.Getenv("OPENAI_API_KEY"))
	ctx := context.Background()

	// Create a simple conversation prompt
	prompt := `
Imagine you are an Italian architect who also writes code.
Describe the similarities between building a cathedral and building software.
`

	// Send the request to the OpenAI API
	resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: openai.F(openai.ChatModelGPT4oMini),
		Messages: openai.F([]openai.ChatCompletionMessageParam{
			{
				Role:    openai.F(openai.ChatCompletionMessageParamRoleUser),
				Content: openai.F([]openai.ChatCompletionContentPartParam{{Text: openai.F(prompt)}}),
			},
		}),
	})

	// Handle any potential errors
	if err != nil {
		log.Fatalf("Failed to communicate with OpenAI: %v", err)
	}

	// Display the model’s response
	fmt.Println("Response from OpenAI:")
	fmt.Println(resp.Output[0].Content[0].Text)
}
