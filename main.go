package main

import (
	"bufio"
	"context"
	"fmt"
	"github.com/openai/openai-go/v3"
	_ "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"os"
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

		chatResponse, err := agent.openAiClient.Chat.Completions.New(context.Background(), openai.ChatCompletionNewParams{
			Messages: conversation,
			Model:    openai.ChatModelGPT4_1,
		})
		if err != nil {
			fmt.Println("error from open ai api", err)
			continue
		}
		conversation = append(conversation, chatResponse.Choices[0].Message.ToParam())
		fmt.Println("Open ai response: ", chatResponse.Choices[0].Message.Content)
	}
	return nil
}
