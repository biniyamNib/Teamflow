FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /teamflow-api ./cmd/api

FROM alpine:3.21
RUN adduser -D -H appuser
WORKDIR /app
COPY --from=builder /teamflow-api /app/teamflow-api
USER appuser
EXPOSE 8080
CMD ["/app/teamflow-api"]
