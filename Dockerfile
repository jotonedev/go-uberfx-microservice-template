FROM golang:1.26-alpine AS build-stage

WORKDIR /app

ARG GIT_HOST
ARG GIT_USERNAME
ARG GIT_TOKEN

# Setup .netrc for private registry
RUN echo "machine ${GIT_HOST} login ${GIT_USERNAME} password ${GIT_TOKEN}" > ~/.netrc
RUN chmod 600 ~/.netrc

RUN go env -w GOCACHE=/go-cache

COPY go.mod go.sum ./
RUN go mod download

COPY ./ ./

RUN --mount=type=cache,target=/go-cache CGO_ENABLED=0 go build -installsuffix 'static' -o /service

FROM alpine/curl:8.17.0 AS release-stage

ARG GO_ENV="production"

ENV GO_ENV=${GO_ENV}

WORKDIR /app

COPY --from=build-stage /service /app/service

EXPOSE 8080
EXPOSE 8090

HEALTHCHECK --interval=20s --timeout=3s --start-period=5s CMD [ "/usr/bin/curl", "-f", "http://127.0.0.1:8080/health" ]

ENTRYPOINT ["/app/service"]
