FROM golang:1.23.12-bookworm

ARG TARGETOS=linux
ARG TARGETARCH

ENV GOTOOLCHAIN=local \
    CGO_ENABLED=0 \
    GOOS=${TARGETOS} \
    GOARCH=${TARGETARCH} \
    INVENTORYFLOW_ADDR=:8080 \
    INVENTORYFLOW_DATA=/data/inventoryflow.json

WORKDIR /workspace
COPY go.mod ./
RUN go mod download
COPY . .
RUN go test ./... -count=1 && go vet ./... && go build -o /usr/local/bin/inventoryflow ./cmd/inventoryflow

VOLUME ["/data"]
EXPOSE 8080
CMD ["/usr/local/bin/inventoryflow"]
