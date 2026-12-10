# Stage 1: Build environment
FROM golang:1.27-alpine AS build
WORKDIR /app

# Cache dependency
COPY go.mod go.sum ./
RUN go mod download

# Build static binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/api ./api


# Stage 2: Minimal runtime enviroment
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app

# Get the binary
COPY --from=build /out/api /api
USER nonroot:nonroot

# Run the api
EXPOSE 8080
ENTRYPOINT ["/api"]
