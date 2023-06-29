
.PHONY: all
all: setup build

.PHONY: setup
setup:
	@echo "Installing dependencies..."
	go get

.PHONY: build
build:
	@echo "Building..."
	go build ./cmd/getfeed
	go build ./cmd/summarizefeed

.PHONY: docker-build
docker-build:
	@echo "Building docker image..."
	docker build -t tsubasaxzzz/feedly-tool:latest .

.PHONY: test
test:
	@echo "Running tests..."
	docker run --rm --name testmysql -e MYSQL_ROOT_PASSWORD="P@ssw0rd1!" -e MYSQL_USER=user1 -e MYSQL_PASSWORD="P@ssw0rd1!" -e BIND-ADDRESS=0.0.0.0 -p 33306:3306 -d mysql:5
	docker stop testmysql
# import DB
#	go test ./...
# mysql -h localhost -P 33306 -u user1 --protocol tcp -p"P@ssw0rd1!"
	
