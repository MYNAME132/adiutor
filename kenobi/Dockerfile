FROM golang:1.24-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /rag .

FROM alpine:3.20
WORKDIR /app
COPY --from=build /rag /rag
EXPOSE 3100
CMD ["/rag"]

FROM golang:1.24-alpine AS dev
RUN go install github.com/air-verse/air@v1.52.3
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
EXPOSE 3100
ENTRYPOINT ["air"]
