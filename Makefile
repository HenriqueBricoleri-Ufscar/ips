
APP_NAME := ips
BUILD_DIR := bin
COMPOSE_FILE := lab/docker-compose.yml

.PHONY: build test vet run fmt clean evaluate \
        lab-up lab-routes lab-test lab-router-test lab-down \
        ips-start ips-stop ips-enable ips-disable \
        ips-test ips-engine-test ips-failclosed-test

# =====================================
# Aplicacao Go
# =====================================

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/ips

test:
	go test ./...

vet:
	go vet ./...

run:
	go run ./cmd/ips

evaluate:
	go run ./cmd/evaluate

fmt:
	gofmt -w ./cmd ./internal

clean:
	rm -rf $(BUILD_DIR)


# =====================================
# Laboratorio Docker
# =====================================

lab-up:
	docker compose -f $(COMPOSE_FILE) up -d --build

lab-routes:
	./lab/scripts/setup-routes.sh

lab-test:
	./lab/scripts/baseline.sh

lab-router-test:
	./lab/scripts/router-outage.sh

lab-down:
	docker compose -f $(COMPOSE_FILE) down --remove-orphans


# =====================================
# Processo IPS
# =====================================

ips-start:
	./lab/scripts/start-ips.sh

ips-stop:
	./lab/scripts/stop-ips.sh


# =====================================
# NFQUEUE / nftables
# =====================================

ips-enable:
	./lab/scripts/enable-nfqueue.sh

ips-disable:
	./lab/scripts/disable-nfqueue.sh

ips-test:
	./lab/scripts/verify-nfqueue.sh

ips-engine-test: ips-test
	bash ./lab/scripts/verify-engine.sh

ips-failclosed-test:
	./lab/scripts/queue-outage.sh
