FROM golang:1.23-bookworm

WORKDIR /app

COPY scripts/fetch-monaco.sh ./scripts/fetch-monaco.sh
RUN ./scripts/fetch-monaco.sh

COPY . .
RUN go build -o /goprep-server ./cmd/server

ENV GOPREP_DATA=/data
EXPOSE 8080

CMD ["/goprep-server", "--addr", ":8080"]
