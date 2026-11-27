# Etapa 1: compilar
FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod main.go ./
RUN go mod tidy && CGO_ENABLED=0 go build -o orders-api .

# Etapa 2: imagen final mínima
FROM alpine:3.20
COPY --from=build /app/orders-api /orders-api
ENV DB_PATH=/data/orders.db
EXPOSE 8002
CMD ["/orders-api"]
