FROM golang:1.23.4-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY ./*.go ./
ARG TARGETOS TARGETARCH
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o gelf-replayer

FROM alpine:3.19.0

COPY --from=builder /app/gelf-replayer /usr/local/bin/gelf-replayer

EXPOSE 12201/tcp 12201/udp

ENTRYPOINT ["gelf-replayer"]
CMD ["server", "--tcp", "--udp"]