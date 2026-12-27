FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod main.go index.html ./
RUN CGO_ENABLED=0 go build -o /uploader .

FROM scratch
COPY --from=build /uploader /uploader
ENTRYPOINT ["/uploader"]
