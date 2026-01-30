# syntax=docker/dockerfile:1

FROM golang:1.25 AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ENV CGO_ENABLED=0
RUN go build -ldflags="-s -w" -o /bin/app ./cmd/app

FROM gcr.io/distroless/static:nonroot
WORKDIR /app
COPY --from=builder /bin/app /app/app
COPY resources /app/resources

EXPOSE 8000
USER nonroot:nonroot
ENTRYPOINT ["/app/app"]
