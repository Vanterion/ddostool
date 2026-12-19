# Cr. Vanterion
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/ddos ./cmd/ddos

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/ddos /app/ddos
COPY proxy.txt.example /app/proxy.txt
ENTRYPOINT ["/app/ddos"]
CMD ["main"]
