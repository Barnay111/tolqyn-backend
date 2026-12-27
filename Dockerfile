# Build stage
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server
# empty folder for uploaded posters, owned by the runtime user (a new volume copies its owner)
RUN mkdir -p /out/uploads

# Run stage
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
COPY --from=build --chown=nonroot:nonroot /out/uploads /data/uploads
ENV UPLOAD_DIR=/data/uploads
EXPOSE 8080
ENTRYPOINT ["/server"]
