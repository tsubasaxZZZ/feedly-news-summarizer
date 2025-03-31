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

	log.Printf("Concurrency: %d\n", concurrency)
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
	config.APIVersion = "2024-06-01"
	config.AzureModelMapperFunc = func(model string) string {
		modelmapper := map[string]string{
			// "gpt-3.5-turbo-0613": "tsunomurchatgpt",
			"gpt-4o": "gpt-4o",
		}
		if val, ok := modelmapper[model]; ok {
			return val
		}
		return model
	}

	client := openai.NewClientWithConfig(config)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Summarize content by using Azure Open AI Service
	limit := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for i, item := range items {
		wg.Add(1)

		item := item
		i := i
		go func(ctx context.Context, item feedly.Item, i int) {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()

			// Check if context is canceled
			select {
			case <-ctx.Done():
				return
			default:
			}

			var status string

			log.Printf("Start summarizing: %s, count: %d\n", item.Title, i+1)
			err := summarizeContentByOpenAI(&item, *client)
			if err != nil {
				log.Println(err)
				status = err.Error()
			}
			// If status contains 429, it means rate limit exceeded. So,break the loop.
			if strings.Contains(status, "429") {
				log.Println("Rate limit exceeded. Stop processing.")
				cancel()
				return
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
		}(ctx, item, i)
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
			Model: openai.GPT4o,
			Messages: []openai.ChatCompletionMessage{
				{
					Role: openai.ChatMessageRoleSystem,
					Content: `
					日本語で記入してください。新機能のリリースを含む場合は、最もインパクトのある新機能と主なサービス、製品に重点を置いて、以下の文章を1～2文で要約してください。要約は極めて簡潔に、400字以内が理想です。日本語に翻訳してください。"
					`,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: sanitizedContent,
				},
			},
			Functions: []openai.FunctionDefinition{{
				Name:        "show_summary",
				Description: "記事のサマリーを400文字程度、4文程度で表示します。製品の種類、読むのにかかるの時間、想定する読者を表示します。",
				Parameters: &jsonschema.Definition{
					Type: jsonschema.Object,
					Properties: map[string]jsonschema.Definition{
						"description": {
							Type: jsonschema.String,
							Description: `記事のサマリーを400文字程度、4文程度。文末は”である調”であること。必ず日本語にすること。日本語でない場合は日本語に翻訳すること。 
							Example: Azure Monitor LogsのテーブルレベルRBACが改善され、特定のテーブルへの権限割り当てが可能になった。以前よりも柔軟に権限を管理でき、より正確なアクセス制御が可能となった。`,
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
	log.Printf("Item Title: %s, Item ID: %s, Item URL: %s, ChatCompletion response: %+v, %+v, %+v\n", item.Title, item.Id, item.Url, summarizedArgs.Description, summarizedArgs.Products, summarizedArgs.Kind)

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
