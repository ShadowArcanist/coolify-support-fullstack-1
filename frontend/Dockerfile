FROM golang:1.22-alpine AS build
WORKDIR /app
COPY main.go .
RUN go build -o frontend main.go

FROM alpine:3.19
COPY --from=build /app/frontend /frontend
EXPOSE 8080
CMD ["/frontend"]
