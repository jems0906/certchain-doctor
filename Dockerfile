FROM golang:1.22-alpine AS build
WORKDIR /src
COPY backend/go.mod ./backend/
RUN cd backend && go mod download
COPY backend ./backend
RUN cd backend && CGO_ENABLED=0 go build -o /out/certchain-doctor ./cmd/api

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/certchain-doctor .
COPY frontend /frontend
EXPOSE 8080
CMD ["./certchain-doctor"]