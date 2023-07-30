package feedly

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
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
	Engagement        int64       `json:"engagement"`
	EngagementRate    float64     `json:"engagementRate"`
	ContentForSummary string
	Url               string
	Products          []string
	SummarizedByAI    sql.NullString
	TimeToReadMin     int
	Kind              string
	Readers           []string
}

type Stream struct {
	Id           string `json:"id"`
	Items        []Item `json:"items"`
	Updated      int64  `json:"updated"`
	Continuation string `json:"continuation"`
	Count        int
	Header       []byte
	MaxItems     int
	NewerThan    int64
}

// Auth is the struct for Feedly auth
// e.g.
//
//	{
//		"id": "c805fcbf-3acf-4302-a97e-d82f9d7c897f",
//		"access_token": "AQAAEg_icFaeyekDi7gKtCL9O1jh...",
//		"expires_in": 3920,
//		"token_type": "Bearer",
//		"plan": "standard"
//	}
type Auth struct {
	Id          string `json:"id"`
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	TokenType   string `json:"token_type"`
	Plan        string `json:"plan"`
}

type FeedlyAPI struct {
	AccessToken  string
	RefreshToken string
	Url          string
	http.Client
}

const (
	feedlyStreamAPIBaseURL    = "https://cloud.feedly.com/v3/streams/contents"
	feedlyAuthTokenAPIBaseURL = "https://cloud.feedly.com/v3/auth/token"
)

var auth *Auth = &Auth{}

func NewStream(streamId string, feedlyToken string, maxItems int, newerThan int64) *Stream {
	return &Stream{
		Id:        streamId,
		MaxItems:  maxItems,
		NewerThan: newerThan,
	}
}

// GetFeedAndDecodeJson gets a feed from Feedly and decodes it to a Stream struct
func (stream *Stream) GetFeedAndDecodeJson(continuation string) error {

	if stream.Id == "" {
		return fmt.Errorf("stream ID cannot be empty")
	}
	auth.getFeedlyToken()

	params := map[string]string{
		"streamId":  stream.Id,
		"count":     fmt.Sprintf("%d", stream.MaxItems),
		"newerThan": fmt.Sprintf("%d", stream.NewerThan),
	}
	if continuation != "" {
		params["continuation"] = continuation
	}

	client := &RealHTTPClient{Client: &http.Client{}}
	res, err := SendAPIRequest(client, "GET", feedlyStreamAPIBaseURL, params, auth.AccessToken, nil)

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
		s := NewStream(stream.Id, auth.AccessToken, stream.MaxItems, stream.NewerThan)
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

		fmt.Printf("%s|%s|%s|%d|%s|%d|%d|%f\n", item.Id, item.Title, item.Author, item.Published, item.Url, len(item.ContentForSummary), item.Engagement, item.EngagementRate)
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
		_, err = tx.Exec("INSERT IGNORE INTO item (id, title, author, published, crawled, content, origin_id, url, engagement, engagementRate) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			item.Id, item.Title, item.Author, publishedDateTime, crawledDateTime, item.ContentForSummary, originMap[item.Origin.StreamId].Id, item.Url, item.Engagement, item.EngagementRate)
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

// CheckFeedlyToken checks if the token is valid
func (auth *Auth) getFeedlyToken() error {
	// Access /v3/profile

	log.Println("Get access token")

	if auth.AccessToken != "" {
		log.Printf("Reuse access token")
		return nil
	}

	// Get access token by using refresh token
	client := &RealHTTPClient{Client: &http.Client{}}
	params := map[string]string{
		"refresh_token": os.Getenv("FEEDLY_REFRESH_TOKEN"),
		"client_id":     "feedlydev",
		"client_secret": "feedlydev",
		"grant_type":    "refresh_token",
	}
	res, err := SendAPIRequest(client, "POST", feedlyAuthTokenAPIBaseURL, params, "", nil)

	log.Printf("Response header: %s", res.Header)

	if res.StatusCode != 200 || err != nil {
		return fmt.Errorf("response status: %s, %s", res.Status, err)
	}

	if err := json.NewDecoder(res.Body).Decode(auth); err != nil {
		log.Printf("%#v", res.Body)
		return err
	}

	return nil
}

// HTTPClient is an interface that defines the methods we need from the http.Client
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// RealHTTPClient is a struct that wraps the http.Client
type RealHTTPClient struct {
	Client *http.Client
}

func (c *RealHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return c.Client.Do(req)
}

func SendAPIRequest(client HTTPClient, method string, urlStr string, params map[string]string, accessToken string, body io.Reader) (*http.Response, error) {
	u, err := url.Parse(urlStr)
	if err != nil {
		return nil, err
	}

	q := u.Query()
	for k, v := range params {
		q.Add(k, v)
	}
	u.RawQuery = q.Encode()
	urlStr = u.String()

	log.Printf("Sending request to %s", urlStr)

	req, err := http.NewRequest(method, urlStr, body)
	if err != nil {
		return nil, err
	}

	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}
