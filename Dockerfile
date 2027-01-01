FROM golang:1.25-alpine AS build

WORKDIR /build
COPY src/go.mod src/go.sum ./
RUN go mod download
COPY src/ ./
RUN CGO_ENABLED=0 go build -o /gitpuller .

FROM alpine:3

RUN apk add --no-cache ca-certificates git \
	# assets/ may be a mounted folder owned by another user
	&& git config --system safe.directory '*'
COPY --from=build /gitpuller /usr/local/bin/gitpuller

# The program writes to ../assets, relative to its working directory
WORKDIR /app/src
VOLUME ["/app/assets"]

# Inside a container the server has to listen beyond localhost
ENV LISTEN_ADDR=0.0.0.0:3000
EXPOSE 3000

CMD ["gitpuller"]
