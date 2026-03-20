.PHONY: run frontend dev

run: frontend
	go run ./cmd/client

frontend:
	cd frontend && npm install && npm run build

dev:
	cd frontend && npm run dev
