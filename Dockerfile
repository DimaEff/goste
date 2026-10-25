FROM golang:alpine3.23

WORKDIR /app

ARG engine_name

# COPY ./go.work ./go.work
# COPY ./tests ./tests
# COPY ./benchmarks ./benchmarks
# COPY ${engine_path} ${engine_path}

COPY . .

WORKDIR /app/${engine_name}

RUN go test .
# RUN go build -o engine ${engine_path}

# RUN ls

# FROM alpine:3.23.3
# COPY --from=build ./engine ./engine
# RUN ls
# RUN ./engine
