FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 go build -o /risk-monitor ./cmd/risk-monitor

FROM python:3.13-slim
# No network inside the container, so install now everything the agent may use:
# a few tools, and the libraries it validates numbers with.
RUN pip install --no-cache-dir numpy pandas \
 && apt-get update \
 && apt-get install -y --no-install-recommends jq sqlite3 \
 && rm -rf /var/lib/apt/lists/*
COPY --from=build /risk-monitor /usr/local/bin/risk-monitor
