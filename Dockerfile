FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/notebook .

FROM alpine:3.22
RUN adduser -D -H -u 10001 app
USER app
COPY --from=build /out/notebook /usr/local/bin/notebook
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=2s --retries=6 CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
ENTRYPOINT ["/usr/local/bin/notebook"]
