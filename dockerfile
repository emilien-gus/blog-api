# Шаг 1: Собираем бинарник с отключенным CGO
FROM golang:1.21 as builder
WORKDIR /app
COPY ./app .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/blog-api .

# Шаг 2: Копируем бинарник в пустой образ
FROM scratch
COPY --from=builder /app/blog-api /blog-api
EXPOSE 8000
CMD ["/blog-api"]