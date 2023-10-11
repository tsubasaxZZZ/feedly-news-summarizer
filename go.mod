module summarize-feedly

go 1.20

require (
	github.com/go-sql-driver/mysql v1.7.1
	github.com/sashabaranov/go-openai v1.14.1
	golang.org/x/net v0.17.0
	summarize-feedly/feedly v0.0.0-00010101000000-000000000000
)

replace summarize-feedly/feedly => ./
