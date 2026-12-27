# Ontwikkelomgeving voor Go-controles. Het serverimage volgt na de CLI.
FROM golang:1.27-bookworm AS dev
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
CMD ["go", "mod", "verify"]
