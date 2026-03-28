package main

import (
	"context"
	"fmt"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func run(ctx context.Context, cfg Config, prompt string) error {
	client := openai.NewClient(option.WithAPIKey(cfg.APIKey), option.WithBaseURL(cfg.BaseURL))

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.UserMessage(prompt),
	}

	for {
		message, err := sendMessage(ctx, client, cfg, messages)
		if err != nil {
			return err
		}

		messages = append(messages, message.ToParam())

		var shouldStopChat = len(message.ToolCalls) == 0
		if shouldStopChat {
			fmt.Println(message.Content)
			return nil
		}

		for _, toolCall := range message.ToolCalls {
			result, err := executeTool(toolCall)
			if err != nil {
				fmt.Fprintf(os.Stderr, "tool error: %v\n", err)
				continue
			}
			messages = append(messages, result)
		}
	}
}

func sendMessage(ctx context.Context, client openai.Client, cfg Config, prevMessages []openai.ChatCompletionMessageParamUnion) (openai.ChatCompletionMessage, error) {
	resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:    cfg.Model,
		Messages: prevMessages,
		Tools:    availableTools(),
	})
	if err != nil {
		return openai.ChatCompletionMessage{}, fmt.Errorf("API request failed: %w", err)
	}
	if len(resp.Choices) == 0 {
		return openai.ChatCompletionMessage{}, fmt.Errorf("API returned no choices")
	}

	return resp.Choices[0].Message, nil
}
