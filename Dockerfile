FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum main.go ./
RUN CGO_ENABLED=0 go build -o /shortener .

FROM gcr.io/distroless/static
COPY --from=build /shortener /shortener
EXPOSE 8000
ENTRYPOINT ["/shortener"]
