FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /bkk-watcher .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /bkk-watcher /bkk-watcher
ENV TZ=Europe/Budapest
EXPOSE 8080
ENTRYPOINT ["/bkk-watcher"]
