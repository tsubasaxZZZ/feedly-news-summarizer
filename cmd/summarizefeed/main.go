package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"log"
	"os"
	"strings"
	"summarize-feedly/feedly"
	"sync"

	openai "github.com/sashabaranov/go-openai"
	"github.com/sashabaranov/go-openai/jsonschema"
	"golang.org/x/net/html"
)

var (
	// Dump results to stdout
	onlyDumpResult = false
	// concurrency
	concurrency = 3
)

func main() {
	// If set -d flag, it only dumps API results
	flag.BoolVar(&onlyDumpResult, "d", false, "Only dump API results")
	// If set -c flag, it changes concurrency
	flag.IntVar(&concurrency, "c", 3, "Concurrency")
	flag.Parse()

	// Get parameter related to DB
	dbConfig := feedly.DBConfig{
		Host:     os.Getenv("DB_HOST"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
	}
	err := dbConfig.ConnectDB()
	if err != nil {
		log.Fatal(err)
	}
	defer dbConfig.CloseDB()
	// Get Feedly content from DB
	// - Get emptied summary content
	items, err := dbConfig.GetEmptiedSummaryItems()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Count items: %d\n", len(items))

	config := openai.DefaultAzureConfig(os.Getenv("AOAI_KEY"), os.Getenv("AOAI_ENDPOINT"))
	config.APIVersion = "2023-07-01-preview"
	config.AzureModelMapperFunc = func(model string) string {
		modelmapper := map[string]string{
			// "gpt-3.5-turbo-0613": "tsunomurchatgpt",
			"gpt-3.5-turbo-16k-0613": "tsunomur-gpt-35-turb-16k",
		}
		if val, ok := modelmapper[model]; ok {
			return val
		}
		return model
	}

	client := openai.NewClientWithConfig(config)

	// Summarize content by using Azure Open AI Service
	limit := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for i, item := range items {
		// Create goroutine for each item. Max 10 goroutines at the same time.
		wg.Add(1)

		item := item
		i := i
		go func() {
			var status string
			limit <- struct{}{}
			defer wg.Done()
			log.Printf("Start summarizing: %s, count: %d\n", item.Title, i+1)
			err := summarizeContentByOpenAI(&item, *client)
			if err != nil {
				log.Println(err)
				status = err.Error()
			}
			// Save summarized content to DB
			if !onlyDumpResult {
				// Start transaction
				tx, err := dbConfig.Db.Begin()
				if err != nil {
					log.Println(err)
					status = err.Error()
				}
				err = dbConfig.UpdateItemSummary(item, status)
				if err != nil {
					tx.Rollback()
					log.Println(err)
				}
				err = tx.Commit()
				if err != nil {
					log.Println(err)
				}
			}
			<-limit
		}()
	}
	wg.Wait()

}

// summarizeContentByOpenAI
func summarizeContentByOpenAI(item *feedly.Item, client openai.Client) error {
	// Request OpenAI API
	htmlStr, _ := html.Parse(strings.NewReader(item.Summary.Content))

	// Delete html tags
	var f func(*html.Node)
	var buf bytes.Buffer
	f = func(n *html.Node) {
		if n.Type == html.TextNode {
			buf.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(htmlStr)
	sanitizedContent := buf.String()

	resp, err := client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: openai.GPT3Dot5Turbo16K0613,
			Messages: []openai.ChatCompletionMessage{
				{
					Role: openai.ChatMessageRoleSystem,
					Content: `
					Please provide as Japanese, don't use English. Provide one or two sentence summary of the following text, emphasizing the most impactful new feature and main service, product if this text including new feature release. Keep the summary extremely brief, ideally within 200 characters. Please translate into Japanese. \n
					Example:
						"Azure Monitor LogsのテーブルレベルRBACが改善され、特定のテーブルへの権限割り当てが可能になった。以前よりも柔軟に権限を管理でき、より正確なアクセス制御が可能となった。"
					Output:
					`,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: sanitizedContent,
				},
			},
			Functions: []openai.FunctionDefinition{{
				Name:        "show_summary",
				Description: "記事のサマリーを200文字程度、2文程度で表示します。製品の種類、読むのにかかるの時間、想定する読者を表示します。",
				Parameters: &jsonschema.Definition{
					Type: jsonschema.Object,
					Properties: map[string]jsonschema.Definition{
						"description": {
							Type:        jsonschema.String,
							Description: "記事のサマリーを200文字程度、2文程度。Length must not exceed 200 characters. Plese example: Azure Monitor LogsのテーブルレベルRBACが改善され、特定のテーブルへの権限割り当てが可能になった。以前よりも柔軟に権限を管理でき、より正確なアクセス制御が可能となった。",
						},
						"product": {
							Type:        jsonschema.Array,
							Description: "製品やサービス名。example: Azure Monitor",
							Items: &jsonschema.Definition{
								Type: jsonschema.String,
							},
						},
						"time": {
							Type:        jsonschema.Number,
							Description: "Time required to complete the reading. example: 5 min",
						},
						"reader": {
							Type:        jsonschema.Array,
							Description: "Expected reader。example: Infra, Developer, Data Scientist, Azure Administrator",
							Items: &jsonschema.Definition{
								Type: jsonschema.String,
							},
						},
						"kind": {
							Type:        jsonschema.String,
							Description: "Don't use Japanese. Kind of the article from example list. Use only from example. Don't use another one. Use English. Never use Japanese. example: Tech, Poem, Tutorial, Announcement",
						},
					},
					Required: []string{"description", "product", "time", "reader", "kind"},
				},
			}},
			FunctionCall: map[string]string{"name": "show_summary"},
		},
	)
	if err != nil {
		return err
	}

	type SummarizedArgs struct {
		Description   string   `json:"description"`
		Products      []string `json:"product"`
		TimeToReadMin int      `json:"time"`
		Kind          string   `json:"kind"`
		Readers       []string `json:"reader"`
	}
	var summarizedArgs SummarizedArgs

	log.Println("FinishReason: ", resp.Choices[0].FinishReason)
	err = json.Unmarshal([]byte(resp.Choices[0].Message.FunctionCall.Arguments), &summarizedArgs)
	if err != nil {
		return err
	}
	log.Printf("Item ID: %s, Item URL: %s, ChatCompletion response: %+v, %+v, %+v\n", item.Id, item.Url, summarizedArgs.Description, summarizedArgs.Products, summarizedArgs.Kind)

	if summarizedArgs.Description != "" {
		item.SummarizedByAI = sql.NullString{String: summarizedArgs.Description, Valid: true}
		item.Products = summarizedArgs.Products
		item.TimeToReadMin = summarizedArgs.TimeToReadMin
		item.Kind = summarizedArgs.Kind
		item.Readers = summarizedArgs.Readers
	} else {
		item.SummarizedByAI = sql.NullString{Valid: false}
	}
	return nil

}
