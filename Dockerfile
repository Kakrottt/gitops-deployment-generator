FROM golang:1.21-alpine AS build

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /bin/gitops-gen ./main.go

FROM gcr.io/distroless/base-debian12

COPY --from=build /bin/gitops-gen /bin/gitops-gen

ENTRYPOINT ["/bin/gitops-gen"]

