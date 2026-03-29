package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/shared"
)

func availableTools() []openai.ChatCompletionToolUnionParam {
	return []openai.ChatCompletionToolUnionParam{
		{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Function: shared.FunctionDefinitionParam{
					Name:        "Read",
					Description: param.NewOpt("Read and return the contents of a file"),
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
		{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Function: shared.FunctionDefinitionParam{
					Name:        "Write",
					Description: param.NewOpt("Write content to a file"),
					Parameters: shared.FunctionParameters{
						"type": "object",
						"properties": map[string]any{
							"file_path": map[string]any{
								"type":        "string",
								"description": "The path to the file to read",
							},
							"content": map[string]any{
								"type":        "string",
								"description": "The content to write to the file",
							},
						},
						"required": []string{"file_path", "content"},
					},
				},
			},
		},
	}
}

func executeTool(toolCall openai.ChatCompletionMessageToolCallUnion) (openai.ChatCompletionMessageParamUnion, error) {
	switch toolCall.Function.Name {
	case "Read":
		return executeReadTool(toolCall)
	case "Write":
		return executeWriteTool(toolCall)
	default:
		return openai.ChatCompletionMessageParamUnion{}, fmt.Errorf("unknown tool: %s", toolCall.Function.Name)
	}
}

func executeReadTool(toolCall openai.ChatCompletionMessageToolCallUnion) (openai.ChatCompletionMessageParamUnion, error) {
	var arguments struct {
		FilePath string `json:"file_path"`
	}
	if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &arguments); err != nil {
		return openai.ChatCompletionMessageParamUnion{}, fmt.Errorf("failed to parse Read arguments: %w", err)
	}

	fileContent, err := os.ReadFile(arguments.FilePath)
	if err != nil {
		return openai.ChatCompletionMessageParamUnion{}, fmt.Errorf("failed to read file %s: %w", arguments.FilePath, err)
	}

	return openai.ToolMessage(string(fileContent), toolCall.ID), nil
}

func executeWriteTool(toolCall openai.ChatCompletionMessageToolCallUnion) (openai.ChatCompletionMessageParamUnion, error) {
	var arguments struct {
		FilePath string `json:"file_path"`
		Content  string `json:"content"`
	}
	if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &arguments); err != nil {
		return openai.ChatCompletionMessageParamUnion{}, fmt.Errorf("failed to parse Write arguments: %w", err)
	}

	err := os.WriteFile(arguments.FilePath, []byte(arguments.Content), 0644)
	if err != nil {
		return openai.ChatCompletionMessageParamUnion{}, fmt.Errorf("failed to write file %s: %w", arguments.FilePath, err)
	}

	return openai.ToolMessage(arguments.Content, toolCall.ID), nil
}
