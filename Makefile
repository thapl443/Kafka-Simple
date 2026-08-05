.PHONY: run-user run-queue run-erp

run-user:
	cd mini-kafka-project/user-service && go run cmd/api/main.go

run-queue:
	cd mini-kafka-project/queue-service && go run cmd/worker/main.go

run-erp:
	cd mini-kafka-project/erp-service && go run cmd/api/main.go

run-img:
	cd mini-kafka-project/image-service && go run cmd/api/main.go

run-log:
	cd mini-kafka-project/log-service && go run cmd/worker/main.go

run-test:
	cd mini-kafka-project/img-test-service && go run cmd/worker/main.go