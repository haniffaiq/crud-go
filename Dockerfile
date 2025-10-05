FROM golang:1.25-alpine AS build
WORKDIR /app
ENV CGO_ENABLED=0 GOTOOLCHAIN=auto
RUN apk add --no-cache git build-base ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /out/api ./cmd/api

FROM gcr.io/distroless/base-debian12:nonroot AS prod
WORKDIR /app
COPY --from=build /out/api /app/api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/api"]