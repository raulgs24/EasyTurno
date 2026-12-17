FROM golang:1.27.5-alpine3.25

RUN apk add --no-cache just \
    && adduser -D tester

ENV GOCACHE=/tmp/go-cache

WORKDIR /app/test

RUN --mount=type=bind,source=go.mod,target=go.mod \
    --mount=type=bind,source=go.sum,target=go.sum \
    go mod download

USER tester

ENTRYPOINT ["just", "test"]
