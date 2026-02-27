FROM golang:bookworm

WORKDIR /app

COPY . .

RUN go mod tidy
RUN make simple-parser-build

CMD [ "make", "simple-parser-start"]