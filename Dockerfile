FROM golang:1.26.3-alpine AS builder

WORKDIR /build

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Build
COPY . .

ARG VERSION=dev
ARG GIT_COMMIT=unknown
ARG BUILD_DATE=unknown

RUN CGO_ENABLED=0 go build \
    -ldflags "-s -w -X github.com/devopssrepractice-oss/sre-toolkit/cmd.Version=${VERSION} -X github.com/devopssrepractice-oss/sre-toolkit/cmd.GitCommit=${GIT_COMMIT} -X github.com/devopssrepractice-oss/sre-toolkit/cmd.BuildDate=${BUILD_DATE}" \
    -o sre-toolkit .

# Runtime
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /build/sre-toolkit /usr/local/bin/sre-toolkit

ENTRYPOINT ["sre-toolkit"]
