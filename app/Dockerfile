FROM docker.io/library/golang:1.27.2-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/nusaclear .

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/nusaclear /app/nusaclear
USER nonroot:nonroot
EXPOSE 8161 8162 8163
ENTRYPOINT ["/app/nusaclear"]
