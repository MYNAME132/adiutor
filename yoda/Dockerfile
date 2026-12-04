FROM golang:1.25-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN go build -o elguja ./cmd/elguja

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/elguja .
EXPOSE 3200
CMD ["./elguja"]

FROM golang:1.25-alpine AS dev
RUN go install github.com/air-verse/air@v1.52.3
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
EXPOSE 3200
ENTRYPOINT ["air"]
