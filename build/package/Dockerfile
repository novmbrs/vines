FROM golang:1.26-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/vines ./cmd/vines

FROM alpine:3.23

RUN addgroup -S vines && adduser -S -G vines vines \
    && mkdir -p /etc/vines /var/lib/vines \
    && chown -R vines:vines /etc/vines /var/lib/vines
COPY --from=build /out/vines /usr/local/bin/vines

USER vines
EXPOSE 8080 8081
ENTRYPOINT ["/usr/local/bin/vines"]
CMD ["serve", "--config", "/etc/vines/config.yaml"]
