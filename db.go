package feedly

import (
	"database/sql"
	"encoding/json"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Transaction struct {
	Id          string
	ItemId      string
	Updated     int64
	Header      string
	CreatedDate time.Time
}

type DBConfig struct {
	Host     string
	User     string
	Password string
	Db       *sql.DB
}

// FindOriginbyStreamID finds origin by streamID
func (dbConfig DBConfig) FindOriginbyStreamID(streamId string) (Origin, error) {
	log.Printf("Finding origin by streamId: %s\n", streamId)
	// Find origin by streamId
	var origin Origin
	var createdDate string
	err := dbConfig.Db.QueryRow("SELECT id, title, streamId, htmlUrl, created_date FROM origin WHERE streamId = ?", streamId).Scan(&origin.Id, &origin.Title, &origin.StreamId, &origin.HtmlUrl, &createdDate)
	if err != nil {
		log.Printf("error finding origin by streamId: %v", err)
		return Origin{}, err
	}

	origin.CreatedDate, err = time.Parse("2006-01-02 15:04:05", createdDate)
	if err != nil {
		log.Printf("error parsing created_date: %v", err)
		return Origin{}, err
	}
	log.Printf("Found origin: %v\n", origin)
	return origin, nil
}

// FindTransactionbyID finds transaction by ID
func (dbConfig DBConfig) FindTransactionbyID(id string) (Transaction, error) {
	log.Printf("Finding transaction by id: %s\n", id)
	// Find transaction by id
	var transaction Transaction
	err := dbConfig.Db.QueryRow("SELECT id, item_id, updated, header FROM transaction WHERE id = ?", id).Scan(&transaction.Id, &transaction.ItemId, &transaction.Updated, &transaction.Header, &transaction.CreatedDate)
	if err != nil {
		log.Printf("error finding transaction by id: %v", err)
		return Transaction{}, err
	}
	log.Printf("Found transaction: %v\n", transaction)
	return transaction, nil
}

// ConnectDB connects to DB
func (dbConfig *DBConfig) ConnectDB() error {
	// Connect DB
	db, err := sql.Open("mysql", dbConfig.User+":"+dbConfig.Password+"@tcp("+dbConfig.Host+":3306)/feedly")
	if err != nil {
		return err
	}
	dbConfig.Db = db
	return nil
}

// GetEmptiedSummaryItems gets all items with emptied summary of content
func (dbConfig DBConfig) GetEmptiedSummaryItems() ([]Item, error) {
	var items []Item
	rows, err := dbConfig.Db.Query("SELECT id, title, author, published, content, origin_id, url FROM item WHERE summarizedByAI is null AND (status IS NULL OR status LIKE '%error, status code:%')")
	if err != nil {
		log.Printf("error getting all items with emptied summary of content: %v", err)
		return items, err
	}
	defer rows.Close()

	for rows.Next() {
		var item Item
		var publishedDateTime string
		err := rows.Scan(&item.Id, &item.Title, &item.Author, &publishedDateTime, &item.Summary.Content, &item.OriginId, &item.Url)
		if err != nil {
			log.Printf("error scanning rows: %v", err)
			continue
		}
		publishedTime, err := time.Parse("2006-01-02 15:04:05", publishedDateTime)
		if err != nil {
			log.Printf("error parsing published: %v", err)
			continue
		}
		item.Published = publishedTime.UnixMilli()
		items = append(items, item)
	}
	return items, nil
}

// CheckConnectDB checks connection to DB
func (dbConfig DBConfig) CheckConnectDB() error {
	return dbConfig.Db.Ping()
}

func (dbConfig DBConfig) CloseDB() error {
	if err := dbConfig.Db.Close(); err != nil {
		log.Printf("error closing database connection: %v", err)
		return err
	}
	return nil
}

// UpdateItemSummary updates item summarizedByAI
func (dbConfig DBConfig) UpdateItemSummary(item Item, status string) error {
	log.Printf("Updating item summary: %s\n", item.Id)
	products, err := json.Marshal(item.Products)
	// If error, set products to nil as SQL NULL
	if err != nil {
		log.Printf("error marshaling products: %v", err)
		products = nil
	}

	readers, err := json.Marshal(item.Readers)
	if err != nil {
		log.Printf("error marshaling readers: %v", err)
		readers = nil
	}
	log.Println("==============id:", item.Id)
	_, err = dbConfig.Db.Exec("UPDATE item SET summarizedByAI = ?, products = ?, status = ?, time = ?, kind = ?, reader = ? WHERE id = ?", item.SummarizedByAI, products, status, item.TimeToReadMin, item.Kind, readers, item.Id)
	if err != nil {
		log.Printf("error updating item summary: %v", err)
		return err
	}

	log.Printf("Updated item summary: %s\n", item.Id)
	return nil
}

// GetLastCrawled gets the last crawled time of a stream
func (dbConfig DBConfig) GetLastCrawledTime() (time.Time, error) {
	var lastCrawledDateTime string
	err := dbConfig.Db.QueryRow("SELECT IF(MAX(crawled) is null, '2025-03-31 11:04:05', MAX(crawled)) FROM item;").Scan(&lastCrawledDateTime)
	if err != nil {
		return time.Time{}, err
	}
	crawledTime, err := time.Parse("2006-01-02 15:04:05", lastCrawledDateTime)
	if err != nil {
		log.Printf("error parsing published: %v", err)
		return time.Time{}, err
	}
	return crawledTime, nil
}
