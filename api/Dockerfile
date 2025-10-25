# ----------------------------------------------
# Base image stage
# ----------------------------------------------
FROM golang:1.23.4-bullseye AS dev-build

WORKDIR /app

RUN go install github.com/air-verse/air@v1.60.0

COPY go.mod go.sum ./

RUN go mod download

COPY . .


# For build production
FROM golang:1.23.4-bullseye As prod-build

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o appBinary

# --------------------------------------------------
# Runner stage
# --------------------------------------------------
# dev runner
FROM dev-build AS dev

WORKDIR /app

CMD [ "air" ]

# prod runner
FROM gcr.io/distroless/static-debian12 AS prod

WORKDIR /

COPY --from=prod-build /app/appBinary ./

EXPOSE 8080

USER nonroot:nonroot

CMD [ "./appBinary" ]