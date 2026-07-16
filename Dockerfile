FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/cybercity-gateway ./cmd/cybercity-gateway

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/cybercity-gateway /cybercity-gateway
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/cybercity-gateway"]
