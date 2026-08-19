FROM golang:1.23-bookworm

WORKDIR /app
COPY . .
RUN ./scripts/fetch-monaco.sh
RUN go build -o /goprep-server ./cmd/server

ENV GOPREP_DATA=/data
EXPOSE 8080

CMD ["/goprep-server", "--addr", ":8080"]
