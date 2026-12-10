FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ff-match .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/ff-match /app/ff-match
ENV GAME_SERVER_PORT=10100
EXPOSE 10100/udp
ENTRYPOINT ["/app/ff-match"]
CMD ["-addr", ":10100"]
