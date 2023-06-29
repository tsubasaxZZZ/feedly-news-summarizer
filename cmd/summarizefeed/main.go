package main

import (
	"bytes"
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"summarize-feedly/feedly"
	"sync"

	openai "github.com/sashabaranov/go-openai"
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

	config := openai.DefaultAzureConfig("97603c55e83443619fe9caa59a6c35b0", "https://tsunomuropenai.openai.azure.com")
	config.AzureModelMapperFunc = func(model string) string {
		modelmapper := map[string]string{
			"gpt-3.5-turbo": "tsunomurchatgpt",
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
			limit <- struct{}{}
			defer wg.Done()
			log.Printf("Start summarizing: %s, count: %d\n", item.Title, i+1)
			summarizeContentByOpenAI(&item, *client)
			// Save summarized content to DB
			if !onlyDumpResult {
				// Start transaction
				tx, err := dbConfig.Db.Begin()
				if err != nil {
					log.Println(err)
				}
				err = dbConfig.UpdateItemSummary(item)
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
			Model: openai.GPT3Dot5Turbo,
			Messages: []openai.ChatCompletionMessage{
				{
					Role: openai.ChatMessageRoleSystem,
					Content: `
					Summarise the following in Japanese. Please clarify who the benefits are to, what the product is and what it can do.
					記事の概要（ending a sentence with a noun or noun phrase)、対象としている読者(target audience)、を200文字以内で説明してください。Don't use "この記事では" on the first line.
					Please translate into Japanese.
					Output:
					`,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: fmt.Sprintf(`タイトル: %s\n記事内容:\n%s`, item.Title, sanitizedContent),
				},
			},
		},
	)
	if err != nil {
		log.Printf("ChatCompletion error: %v\n", err)
		return err
	}
	log.Printf("Item ID: %s, Item URL: %s, ChatCompletion response: %+v\n", item.Id, item.Url, resp.Choices[0].Message.Content)
	if resp.Choices[0].Message.Content != "" {
		item.SummarizedByAI = sql.NullString{String: resp.Choices[0].Message.Content, Valid: true}
	} else {
		item.SummarizedByAI = sql.NullString{Valid: false}
	}
	return nil

}
