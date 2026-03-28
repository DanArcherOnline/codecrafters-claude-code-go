package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/shared"
)

func main() {
	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.Parse()

	if prompt == "" {
		panic("Prompt must not be empty")
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	baseUrl := os.Getenv("OPENROUTER_BASE_URL")
	if baseUrl == "" {
		baseUrl = "https://openrouter.ai/api/v1"
	}

	if apiKey == "" {
		panic("Env variable OPENROUTER_API_KEY not found")
	}

	var message openai.ChatCompletionMessage
	var messages []openai.ChatCompletionMessageParamUnion
	var stop bool

	for !stop {
		client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))
		resp, err := client.Chat.Completions.New(context.Background(),
			openai.ChatCompletionNewParams{
				Model: "anthropic/claude-haiku-4.5",
				Messages: []openai.ChatCompletionMessageParamUnion{
					{
						OfUser: &openai.ChatCompletionUserMessageParam{
							Content: openai.ChatCompletionUserMessageParamContentUnion{
								OfString: openai.String(prompt),
							},
						},
					},
				},
				Tools: []openai.ChatCompletionToolUnionParam{
					{
						OfFunction: &openai.ChatCompletionFunctionToolParam{
							Function: shared.FunctionDefinitionParam{
								Name:        "Read",
								Description: param.Opt[string]{Value: "Read and return the contents of a file"},
								Parameters: shared.FunctionParameters{
									"type": "object",
									"properties": map[string]any{
										"file_path": map[string]any{
											"type":        "string",
											"description": "The path to the file to read",
										},
									},
									"required": []string{"file_path"},
								},
							},
						},
					},
				},
			},
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if len(resp.Choices) == 0 {
			panic("No choices in response")
		}

		message = resp.Choices[0].Message
		messages = append(messages, message.ToParam())

		if message.ToolCalls != nil {
			fmt.Println(message.Content)
			os.Exit(0)
		}

		for _, toolCall := range message.ToolCalls {
			if toolCall.Function.Name == "Read" {
				var arguments struct {
					FilePath string `json:"file_path"`
				}
				err := json.Unmarshal([]byte(toolCall.Function.Arguments), &arguments)
				if err != nil {
					panic(err)
				}

				fileContent, err := os.ReadFile(arguments.FilePath)
				if err != nil {
					panic(err)
				}

				toolCallResult := openai.ToolMessage(toolCall.ID, string(fileContent))
				messages = append(messages, toolCallResult)
			}
		}
	}

	// You can use print statements as follows for debugging, they'll be visible when running tests.
	// fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")
}
