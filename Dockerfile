FROM golang:1.27.5-alpine3.25 AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/bot ./cmd/bot

FROM alpine:3.25
RUN adduser -D -g '' bot
USER bot
COPY --from=build /bin/bot /bin/bot
ENTRYPOINT ["/bin/bot"]
