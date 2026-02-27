FROM golang:alpine
RUN apk add build-base
RUN mkdir /app
ADD . /app
WORKDIR /app
RUN CGO_ENABLED=1 go build -o main .
EXPOSE 8080
CMD ["/app/main"]