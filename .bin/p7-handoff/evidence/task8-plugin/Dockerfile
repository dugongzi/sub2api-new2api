FROM --platform=$BUILDPLATFORM golang:1.26.11 AS build
ARG TARGETARCH
WORKDIR /src
COPY --from=sdk go.mod go.sum ./
COPY --from=sdk pkg/pluginapi/v1/ ./pkg/pluginapi/v1/
COPY transport/main.go ./fixture/main.go
COPY pack/main.go ./pack/main.go
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -mod=readonly -trimpath -ldflags='-s -w' -o /tmp/plugin ./fixture && go run ./pack /tmp/plugin "$TARGETARCH" /out
FROM scratch
COPY --from=build /out/ /
