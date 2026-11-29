FROM golang:1.23-alpine AS build
ARG BUILD_REF=dev
ARG IMAGE_DIGEST=sha256:dev
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags="-s -w -X main.buildRef=${BUILD_REF} -X main.imageDigest=${IMAGE_DIGEST}" \
    -o /out/notebook .

FROM alpine:3.22
ARG BUILD_REF=dev
ARG IMAGE_DIGEST=sha256:dev
LABEL org.opencontainers.image.revision="${BUILD_REF}" \
      org.opencontainers.image.source="https://github.com/ukituki-ps/notebook" \
      org.opencontainers.image.version="${BUILD_REF}"
RUN adduser -D -H -u 10001 app
USER app
COPY --from=build /out/notebook /usr/local/bin/notebook
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=2s --retries=6 CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
ENTRYPOINT ["/usr/local/bin/notebook"]
