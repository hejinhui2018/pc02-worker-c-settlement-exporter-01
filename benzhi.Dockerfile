FROM golang:1.23.12-bookworm

ENV GOTOOLCHAIN=local
ENV CGO_ENABLED=0

WORKDIR /workspace
COPY . .

RUN go test ./...
RUN go vet ./...
RUN go build ./cmd/settlement-exporter
