package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"github.com/openai/openai-go/v3"
	_ "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
	"os"
	"strings"
)

/**
1/ To take input from cli
2/ To pass the input from cli to llm and get a response
3/ To structure the code better for allowing us to add more tools later
*/
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	getUserMessage := func() (string, bool) {
		if !scanner.Scan() {
			return "", false
		}
		return scanner.Text(), true
	}

	apiKey, ok := os.LookupEnv("OPEN_AI_API_KEY_CLI_APP")
	if !ok {
		panic("api key not found for openai")
	}

	openAiClient := openai.NewClient(option.WithAPIKey(apiKey))
	agent := NewAiAgent(openAiClient, getUserMessage)
	err := agent.Run()
	if err != nil {
		fmt.Println("Error calling agent loop", err)
	} else {
		fmt.Println("Done..")
	}

}

type Agent struct {
	openAiClient   openai.Client
	getUserMessage func() (string, bool)
}

func NewAiAgent(openAiClient openai.Client, getUserMessage func() (string, bool)) Agent {
	return Agent{
		openAiClient:   openAiClient,
		getUserMessage: getUserMessage,
	}
}

func (agent *Agent) Run() error {
	conversation := []openai.ChatCompletionMessageParamUnion{}

	for {
		fmt.Print("User Message: ")
		message, ok := agent.getUserMessage()
		if !ok {
			fmt.Println("good bye ...")
			break
		}
		conversation = append(conversation, openai.UserMessage(message))

		for {

			listFileTool := fileTool{}

			chatResponse, err := agent.openAiClient.Chat.Completions.New(context.Background(), openai.ChatCompletionNewParams{
				Messages: conversation,
				Model:    openai.ChatModelGPT4_1,
				Tools: []openai.ChatCompletionToolUnionParam{
					listFileTool.GetOpenAiTool(),
				},
			})
			if err != nil {
				fmt.Println("error from open ai api", err)
				continue
			}

			conversation = append(conversation, chatResponse.Choices[0].Message.ToParam())
			if len(chatResponse.Choices[0].Message.ToolCalls) > 0 {
				for _, toolCall := range chatResponse.Choices[0].Message.ToolCalls {
					args := make(map[string]interface{})
					err = json.Unmarshal([]byte(toolCall.Function.Arguments), &args)
					if err != nil {
						fmt.Println("Error unmarshalling tool call function arguments for function ", toolCall.Function.Name, err)
						conversation = append(conversation, openai.ToolMessage(err.Error(), toolCall.ID))
						continue
					}
					toolResponse := ""
					switch toolCall.Function.Name {
					case "list_files":
						toolResponse = listFileTool.Execute(args)
					default:
						toolResponse = "tool not found"
					}
					conversation = append(conversation, openai.ToolMessage(toolResponse, toolCall.ID))
				}
				continue
			}

			fmt.Println("Open ai response: ", chatResponse.Choices[0].Message.Content)
			break
		}
	}
	return nil
}

type fileTool struct {
}

func (f *fileTool) GetOpenAiTool() openai.ChatCompletionToolUnionParam {
	return openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
		Name:        "list_files",
		Description: openai.String("Tool used for listing files in the given directory path in parameters, use this tool when you want to list files"),
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"directory_path": map[string]interface{}{
					"type":        "string",
					"description": "directory path for which you want the list eg. ./ or ../ or ./Desktop/someFolder",
				},
			},
			"required": []string{"directory_path"},
		},
	})
}

func (f *fileTool) Execute(args map[string]any) string {
	dirPath, _ := args["directory_path"].(string)
	if dirPath == "" {
		return "directory_path is required"
	}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return fmt.Sprintf("failed to read dir %q with err %v", dirPath, err)
	}

	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}

	return strings.Join(names, "\n")
}
