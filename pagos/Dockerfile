FROM golang:1.27.4 AS compilacion
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -o /pagos .

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=compilacion /pagos /pagos
EXPOSE 8081
ENTRYPOINT ["/pagos"]
