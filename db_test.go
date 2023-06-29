package feedly

import (
	"log"
	"os"
	"testing"
)

var (
	dbConfig DBConfig
)

func TestMain(m *testing.M) {

	m.Run()

}
func TestGetEmptiedSummaryItems(t *testing.T) {
	// Get parameter related to DB
	dbConfig = DBConfig{
		Host:     os.Getenv("DB_HOST"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
	}
	err := dbConfig.ConnectDB()
	if err != nil {
		log.Fatal(err)
	}
	err = dbConfig.CheckConnectDB()
	if err != nil {
		log.Fatal(err)
	}
	defer dbConfig.CloseDB()
	log.Printf("%#v\n", dbConfig)

	/*
		// Create test table and insert test data
		_, err = db.Exec("CREATE TABLE item (id INT, title VARCHAR(255), author VARCHAR(255), published DATETIME, content TEXT, origin_id INT, url VARCHAR(255), summarizedByAI VARCHAR(255))")
		if err != nil {
			t.Fatalf("error creating test table: %v", err)
		}
		defer db.Exec("DROP TABLE item")
		_, err = db.Exec("INSERT INTO item (id, title, author, published, content, origin_id, url, summarizedByAI) VALUES (1, 'Test Item', 'Test Author', '2022-01-01 00:00:00', 'Test Content', 1, 'http://example.com', NULL)")
		if err != nil {
			t.Fatalf("error inserting test data: %v", err)
		}
	*/

	// Call function being tested
	items, err := dbConfig.GetEmptiedSummaryItems()
	log.Printf("Count items: %d\n", len(items))
	if err != nil {
		t.Fatalf("error calling GetEmptiedSummaryItems: %v", err)
	}

	// Check results
	if len(items) == 0 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	log.Printf("%#v\n", items[0])
	if items[0].Id == "" {
		t.Errorf("expected item ID 1, got %s", items[0].Id)
	}
	if items[0].Title == "" {
		t.Errorf("expected item title 'Test Item', got '%s'", items[0].Title)
	}
	if items[0].Author == "" {
		t.Errorf("expected item author 'Test Author', got '%s'", items[0].Author)
	}
	if items[0].Published == 0 {
		t.Errorf("expected item published 1640995200000, got %d", items[0].Published)
	}
	//	if items[0].Summary.Content == "" {
	//		t.Errorf("expected item content 'Test Content', got '%s'", items[0].Summary.Content)
	//	}
	if items[0].OriginId == "" {
		t.Errorf("expected item origin ID 1, got %s", items[0].OriginId)
	}
	if items[0].Url == "" {
		log.Printf("%#v\n", items[0])
		t.Errorf("expected item URL 'http://example.com', got '%s'", items[0].Url)
	}
	if items[0].SummarizedByAI.Valid {
		t.Errorf("expected item summarizedByAI '', got '%s'", items[0].SummarizedByAI.String)
	}
}
