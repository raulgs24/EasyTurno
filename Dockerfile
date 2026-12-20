FROM golang:1.27.5-alpine3.25

RUN apk add --no-cache just=1.59.0-r0 \
    && adduser -D -u 1000 tester

ENV GOCACHE=/tmp/go-cache

WORKDIR /app/test

RUN --mount=type=bind,source=go.mod,target=go.mod \
    --mount=type=bind,source=go.sum,target=go.sum \
    go mod download

USER 1000

ENTRYPOINT ["just", "test"]