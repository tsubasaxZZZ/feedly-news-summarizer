package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"summarize-feedly/feedly"
	"time"
)

var (
	// FEEDLY_TOKEN is Feedly API Token
	feedlyToken string
	// MAX_ITEMS is the number of items to get
	maxItems int
	// newerThan is the Unix timestamp with milliseconds
	newerThan int64
	// Flag for only getting from Feedly
	onlyGetItems bool
	// Flag for only checking connection to DB
	onlyCheckConnectDB bool

	// DB Config
	dbConfig feedly.DBConfig

	streamId string
)

func init() {

}

func checkAndSetVariables() error {

	feedlyToken = os.Getenv("FEEDLY_REFRESH_TOKEN")

	// Get parameter related to DB
	dbConfig = feedly.DBConfig{
		Host:     os.Getenv("DB_HOST"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
	}

	// Check each parameter
	if feedlyToken == "" {
		return fmt.Errorf("FEEDLY_REFRESH_TOKEN is not set")
	}
	if dbConfig.Host == "" {
		return fmt.Errorf("DB_HOST is not set")
	}
	if dbConfig.User == "" {
		return fmt.Errorf("DB_USER is not set")
	}
	if dbConfig.Password == "" {
		return fmt.Errorf("DB_PASSWORD is not set")
	}

	// Get streamId from environment variable or flag
	if streamId == "" {
		streamId = os.Getenv("STREAM_ID")
		if streamId == "" {
			return fmt.Errorf("streamId is not set")
		}
	}

	return nil
}

func main() {
	// Get flag
	flag.Int64Var(&newerThan, "n", 0, "Unix timestamp with milliseconds")
	flag.IntVar(&maxItems, "c", 10, "Number of items to get")
	flag.BoolVar(&onlyGetItems, "f", false, "Only get items from Feedly")
	flag.BoolVar(&onlyCheckConnectDB, "d", false, "Only check connection to DB")
	flag.StringVar(&streamId, "s", "", "Stream ID")
	flag.Parse()

	// Check environment variables
	err := checkAndSetVariables()
	if err != nil {
		log.Fatal(err)
	}

	if !onlyGetItems {
		err := dbConfig.ConnectDB()
		if err != nil {
			log.Fatal(err)
		}
		defer dbConfig.CloseDB()
		// Check Connect DB
		if onlyCheckConnectDB {
			log.Println("Check Connect DB")
			err = dbConfig.CheckConnectDB()
			if err != nil {
				log.Fatal(err)
			}
			log.Println("Connect DB Succeeded")
			return
		}
		// Get newerThan from DB
		log.Printf("Newer than: %d\n", newerThan)
		if newerThan == 0 {
			lastCrawledTime, err := dbConfig.GetLastCrawledTime()
			log.Printf("Last crawled time: %v\n", lastCrawledTime)
			if err != nil {
				log.Fatal(err)
			}
			newerThan = lastCrawledTime.UnixMilli()
		}
	} else {
		// if newerThan is not set, set it to 1 day ago
		if newerThan == 0 {
			newerThan = time.Now().AddDate(0, 0, -1).UnixMilli()
		}

	}

	// Call GetFeed with a URL with sprintf
	// Convert the response to a Stream struct
	stream := feedly.NewStream(streamId, feedlyToken, maxItems, newerThan)
	err = stream.GetFeedAndDecodeJson("")
	if err != nil {
		log.Fatal(err)
	}

	// Save feed to DB
	if !onlyGetItems {
		err := stream.SaveFeedToDB(dbConfig)
		if err != nil {
			log.Fatal(err)
		}
	}
}
