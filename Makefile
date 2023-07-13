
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

.PHONY: docker-build-push
docker-build-push:
	@echo "Building docker image..."
	docker build -t tsubasaxzzz/feedly-tool:latest .
	docker build -f Dockerfile.web -t tsubasaxzzz/feedly-web .
	@echo "Pusshing docker image..."
	docker push tsubasaxzzz/feedly-tool:latest
	docker push tsubasaxzzz/feedly-web:latest

.PHONY: test
test:
	@echo "Running tests..."
	docker compose rm -sfv
	docker compose up --wait -d
	docker compose rm -sfv
# import DB
#	go test ./...
# mysql -h localhost -P 33306 -u user1 --protocol tcp -p"P@ssw0rd1!"

.PHONY: start-db
start-db:
	@echo "Starting DB..."
	docker compose up --wait -d

.PHONY: stop-db
stop-db:
	@echo "Stopping DB..."
	docker compose rm -sfv

.PHONY: start-phpmyadmin
start-phpmyadmin:
	@echo "Starting phpmyadmin..."
	docker run -d -e PMA_HOST=$(DB_HOST) -e PMA_USER=$(DB_USER) -e PMA_PASSWORD=$(DB_PASSWORD) -p 8080:80 --name myphpmyadmin phpmyadmin
.PHONY: stop-phpmyadmin
stop-phpmyadmin:
	@echo "Stopping phpmyadmin..."
	docker rm -f myphpmyadmin

.PHONY: deploy-to-containerapps
deploy-to-containerapps: deploy-to-containerapps-getfeed deploy-to-containerapps-summarizefeed deploy-to-containerapps-web

.PHONY: deploy-to-containerapps-getfeed
deploy-to-containerapps-getfeed:
	@echo "Deploying getfeed to containerapps..."
	az containerapp job create \
    --name "getfeed" --resource-group "$(RESOURCE_GROUP)"  --environment "$(ENVIRONMENT)" \
    --trigger-type "Schedule" \
    --replica-timeout 1800 --replica-retry-limit 1 --replica-completion-count 1 --parallelism 1 \
    --image "tsubasaxzzz/feedly-tool:latest" \
    --cpu "0.25" --memory "0.5Gi" \
    --cron-expression "0 * * * *" \
    --command "/getfeed" \
    --secrets "db-password=$(DB_PASSWORD)" "feedly-refresh-token=$(FEEDLY_REFRESH_TOKEN)" \
    --env-vars "DB_HOST=$(DB_HOST)" "DB_USER=$(DB_USER)" "DB_PASSWORD=secretref:db-password" "FEEDLY_REFRESH_TOKEN=secretref:feedly-refresh-token" "STREAM_ID=$(STREAM_ID)"

.PHONY: deploy-to-containerapps-summarizefeed
deploy-to-containerapps-summarizefeed:
	@echo "Deploying summarizefeed to containerapps..."
	az containerapp job create \
    --name "summarizefeed" --resource-group "$(RESOURCE_GROUP)"  --environment "$(ENVIRONMENT)" \
    --trigger-type "Schedule" \
    --replica-timeout 1800 --replica-retry-limit 1 --replica-completion-count 1 --parallelism 1 \
    --image "tsubasaxzzz/feedly-tool:latest" \
    --cpu "0.25" --memory "0.5Gi" \
    --cron-expression "30 * * * *" \
	--command "/summarizefeed" \
	--secrets  "db-password=$(DB_PASSWORD)" "aoai-key=$(AOAI_KEY)" \
	--env-vars "DB_HOST=$(DB_HOST)" "DB_USER=$(DB_USER)" "DB_PASSWORD=secretref:db-password" "AOAI_KEY=secretref:aoai-key" "AOAI_ENDPOINT=$(AOAI_ENDPOINT)"

.PHONY: deploy-to-containerapps-web
deploy-to-containerapps-web:
	@echo "Deploying feedly-web to containerapps..."
	 az containerapp create \
	 -n feedlyweb \
	 -g $(RESOURCE_GROUP) \
	 --image tsubasaxzzz/feedly-web:latest \
	 --environment $(ENVIRONMENT) \
	 --secrets  "db-password=$(DB_PASSWORD)" "aoai-key=$(AOAI_KEY)" \
	 --env-vars "DB_PASSWORD=secretref:db-password" "AOAI_KEY=secretref:aoai-key" "DB_HOST=$(DB_HOST)" "DB_USER=$(DB_USER)" "DB_NAME=$(DB_NAME)" "AOAI_ENDPOINT=$(AOAI_ENDPOINT)" \
	 --ingress 'external' --target-port 3000 --exposed-port 3000

.PHONY: delete-job
delete-job:
	@echo "Deleting job..."
	az containerapp job delete -g $(RESOURCE_GROUP) -n getfeed -y
