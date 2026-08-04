FROM golang:1.26-alpine as builder
RUN apk add --update git

WORKDIR /app

COPY . .

RUN go mod download && go build

FROM alpine
RUN apk add --update --no-cache ca-certificates openssl postgresql-client
COPY --from=builder /app/ethstat /app/
COPY --from=builder /app/build/ethstat/server/docker-entrypoint.sh /app/

RUN chmod +x /app/docker-entrypoint.sh && \
    chmod +x /app/ethstat

EXPOSE 8080

ENTRYPOINT ["/app/docker-entrypoint.sh"]

CMD ["/app/ethstat", "server"]
