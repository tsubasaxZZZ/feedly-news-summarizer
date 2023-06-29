package feedly

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"
)

type Summary struct {
	Content string `json:"content"`
}

type Content struct {
	Content string `json:"content"`
}

type Origin struct {
	Id          int64
	Title       string `json:"title"`
	StreamId    string `json:"streamId"`
	HtmlUrl     string `json:"htmlUrl"`
	CreatedDate time.Time
}

type Alternate struct {
	Href string `json:"href"`
}

type Item struct {
	Id                string      `json:"id"`
	OriginId          string      `json:"originId"`
	Origin            Origin      `json:"origin"`
	Title             string      `json:"title"`
	Author            string      `json:"author"`
	Published         int64       `json:"published"`
	Summary           Summary     `json:"summary"`
	Content           Content     `json:"content"`
	Alternates        []Alternate `json:"alternate"`
	CanonicalURL      string      `json:"canonicalUrl"`
	Crawled           int64       `json:"crawled"`
	ContentForSummary string
	Url               string
	SummarizedByAI    sql.NullString
}

type Stream struct {
	Id           string `json:"id"`
	Items        []Item `json:"items"`
	Updated      int64  `json:"updated"`
	Continuation string `json:"continuation"`
	Count        int
	Header       []byte
	FeedlyToken  string
	MaxItems     int
	NewerThan    int64
}

const (
	feedlyStreamAPIBaseURL = "https://cloud.feedly.com/v3/streams/contents"
)

func NewStream(streamId string, feedlyToken string, maxItems int, newerThan int64) *Stream {
	return &Stream{
		Id:          streamId,
		FeedlyToken: feedlyToken,
		MaxItems:    maxItems,
		NewerThan:   newerThan,
	}
}

func (stream Stream) buildUrl(continuation string) (string, error) {
	if stream.Id == "" {
		return "", fmt.Errorf("stream ID cannot be empty")
	}
	baseUrl, err := url.Parse(feedlyStreamAPIBaseURL)
	if err != nil {
		return "", err
	}
	params := url.Values{}
	params.Add("streamId", stream.Id)
	params.Add("count", fmt.Sprintf("%d", stream.MaxItems))
	params.Add("newerThan", fmt.Sprintf("%d", stream.NewerThan))
	if continuation != "" {
		params.Add("continuation", continuation)
	}
	baseUrl.RawQuery = params.Encode()
	return baseUrl.String(), nil
}

// GetFeedAndDecodeJson gets a feed from Feedly and decodes it to a Stream struct
func (stream *Stream) GetFeedAndDecodeJson(continuation string) error {

	url, err := stream.buildUrl(continuation)
	if err != nil {
		return err
	}
	log.Println("Getting feed from: ", url)
	// return nil

	req, err := http.NewRequest(
		http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Add(
		"Authorization",
		fmt.Sprintf("Bearer %s", stream.FeedlyToken))

	res, err := (&http.Client{}).Do(req)

	// Print response header
	log.Printf("Response header: %s", res.Header)

	if res.StatusCode != 200 || err != nil {
		return fmt.Errorf("response status: %s, %s", res.Status, err)
	}
	//stream.Continuation = ""
	if err := json.NewDecoder(res.Body).Decode(stream); err != nil {
		log.Printf("%#v", res.Body)
		return err
	}
	// If continuation is not empty, call GetFeedAndDecodeJson again.
	if stream.Continuation != "" {
		s := NewStream(stream.Id, stream.FeedlyToken, stream.MaxItems, stream.NewerThan)
		err := s.GetFeedAndDecodeJson(stream.Continuation)
		if err != nil {
			log.Fatal(err)
		}
		// Append to stream
		stream.Items = append(stream.Items, s.Items...)
	}
	stream.Header, err = json.Marshal(res.Header)
	if err != nil {
		return err
	}

	// Modify each item
	for i := range stream.Items {
		item := &stream.Items[i] // Get a reference to the slice element
		// if CanonicalURL is empty, use the first Alternate Href
		item.Url = item.CanonicalURL
		if item.Url == "" {
			item.Url = item.Alternates[0].Href
		}

		// if item.Summary.Content is larger than item.Content, use item.Summary.Content
		item.ContentForSummary = item.Content.Content
		if len(item.Summary.Content) > len(item.Content.Content) {
			item.ContentForSummary = item.Summary.Content
		}

		fmt.Printf("%s|%s|%s|%d|%s|%d\n", item.Id, item.Title, item.Author, item.Published, item.Url, len(item.ContentForSummary))
	}

	// Set the number of items to Count
	stream.Count = len(stream.Items)
	fmt.Println("Count:", stream.Count)

	return nil
}

// SaveFeedToDB saves a feed to DB
func (stream *Stream) SaveFeedToDB(dbConfig DBConfig) error {

	// Start transaction
	tx, err := dbConfig.Db.Begin()
	if err != nil {
		return err
	}

	// First, insert all unique origins into the origin table
	originMap := make(map[string]Origin)
	for _, item := range stream.Items {
		if _, ok := originMap[item.Origin.StreamId]; !ok {
			// this origin is not yet in our map
			origin, err := dbConfig.FindOriginbyStreamID(item.Origin.StreamId)
			if err != nil {
				if err == sql.ErrNoRows {
					// Insert into origin
					res, err := tx.Exec("INSERT INTO origin (streamId, title, htmlUrl) VALUES (?, ?, ?)",
						item.Origin.StreamId, item.Origin.Title, item.Origin.HtmlUrl)
					if err != nil {
						tx.Rollback()
						return err
					}
					origin.Id, err = res.LastInsertId()
					if err != nil {
						tx.Rollback()
						return err
					}
				} else {
					tx.Rollback()
					return err
				}
			}
			originMap[item.Origin.StreamId] = origin
		}
	}

	// Insert all unique transaction into the transaction table
	transID := fmt.Sprintf("%d-%s", time.Now().UnixMilli(), stream.Id)

	for _, item := range stream.Items {
		log.Printf("Inserting %s, %s, %s\n", item.Id, item.Title, item.Url)

		// Insert into item
		// - Convert Unix milliseconds to datetime for SQL
		publishedDateTime := time.Unix(0, item.Published*int64(time.Millisecond))
		crawledDateTime := time.Unix(0, item.Crawled*int64(time.Millisecond))
		_, err = tx.Exec("INSERT IGNORE INTO item (id, title, author, published, crawled, content, origin_id, url) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			item.Id, item.Title, item.Author, publishedDateTime, crawledDateTime, item.ContentForSummary, originMap[item.Origin.StreamId].Id, item.Url)
		if err != nil {
			// If there's an error, rollback the transaction
			tx.Rollback()
			return err
		}

		// Insert into transaction
		_, err = tx.Exec("INSERT INTO transaction (id, item_id, updated, header) VALUES (?, ?, ?, ?)",
			transID, item.Id, stream.Updated, stream.Header)
		if err != nil {
			// If there's an error, rollback the transaction
			tx.Rollback()
			return err
		}
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return err
	}

	return nil
}
