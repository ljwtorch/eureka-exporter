FROM golang:1.27.5-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY main.go ./
COPY collector/ ./collector/
COPY config/ ./config/
COPY eureka/ ./eureka/
RUN CGO_ENABLED=0 go build -trimpath -o /eureka-exporter .

FROM alpine:latest
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /eureka-exporter /eureka-exporter
COPY --from=build --chmod=0444 /app/config/config.example.yaml /config.yaml
USER 65532:65532
EXPOSE 9080
ENTRYPOINT ["/eureka-exporter"]
CMD ["--config.file", "/config.yaml"]
