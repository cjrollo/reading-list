FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Runs the checks and tests. ./scripts/test.sh uses this stage.
FROM source AS test
CMD ["sh", "-c", "test -z \"$(gofmt -l .)\" || { echo 'These files need gofmt:'; gofmt -l .; exit 1; }; go vet ./... && go test ./..."]

FROM source AS build
ARG TARGETOS TARGETARCH
ENV CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH
RUN go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/server ./cmd/fakesources

# Stands in for Open Library in the whole-app tests.
FROM gcr.io/distroless/static-debian12:nonroot AS fakesources
COPY --from=build /out/fakesources /fakesources
ENTRYPOINT ["/fakesources"]

FROM gcr.io/distroless/static-debian12:nonroot AS app
COPY --from=build /out/server /server
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=4s --start-period=20s --start-interval=1s CMD ["/server", "health"]
ENTRYPOINT ["/server"]
