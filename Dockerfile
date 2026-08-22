FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/cry-085 ./cmd/server

FROM alpine:3.22
RUN addgroup -S workflow && adduser -S -G workflow workflow && mkdir -p /app/var/files && chown -R workflow:workflow /app
WORKDIR /app
COPY --from=build /out/cry-085 /app/cry-085
COPY migrations /app/migrations
USER workflow
EXPOSE 8080
ENTRYPOINT ["/app/cry-085"]
