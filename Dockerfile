FROM golang:1.26.4-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /eureka-exporter .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /eureka-exporter /eureka-exporter
COPY --from=build /app/config/config.example.yaml /config.yaml
EXPOSE 9080
ENTRYPOINT ["/eureka-exporter"]
CMD ["--config.file", "/config.yaml"]
