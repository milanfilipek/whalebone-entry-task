FROM golang:1.21-alpine AS build

WORKDIR /src
COPY go.mod .
COPY go.sum .
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/app ./


FROM alpine:3.18
RUN adduser -D app
COPY --from=build /app/app /usr/local/bin/app
USER app
EXPOSE 8080
CMD ["/usr/local/bin/app"]