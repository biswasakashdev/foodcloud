run:
	go build -o bin/app cmd/api/main.go && ./bin/app

build:
	docker build -t biswasakash/food-cloud:latest .
