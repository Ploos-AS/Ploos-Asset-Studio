FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/ploos-asset-studio ./cmd/ploos-asset-studio

FROM alpine:3.23
RUN addgroup -g 10001 studio && adduser -D -H -u 10001 -G studio studio && mkdir /data && chown studio:studio /data && chmod 0700 /data
COPY --from=build /out/ploos-asset-studio /usr/local/bin/
USER 10001:10001
ENV PLOOS_ASSET_STUDIO_DATA=/data PLOOS_ASSET_STUDIO_ADDR=127.0.0.1:18095
ENTRYPOINT ["ploos-asset-studio"]
CMD ["serve"]
