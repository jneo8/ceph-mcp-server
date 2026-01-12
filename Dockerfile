# Stage 1: Build the Go binary
# Using Ubuntu 24.04 as base for newer Ceph libraries
FROM ubuntu:24.04 AS ceph-builder

# Install Go and Ceph development libraries
RUN apt-get update && apt-get install -y \
    wget \
    git \
    make \
    bash \
    gcc \
    librados-dev \
    librbd-dev \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# Install Go 1.24.2
ENV GO_VERSION=1.24.2
RUN wget -q https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz && \
    tar -C /usr/local -xzf go${GO_VERSION}.linux-amd64.tar.gz && \
    rm go${GO_VERSION}.linux-amd64.tar.gz

ENV PATH="/usr/local/go/bin:${PATH}"
ENV GOPATH="/go"
ENV PATH="${GOPATH}/bin:${PATH}"

WORKDIR /build

# Copy all source files (including Makefile)
COPY . .

# Build arguments for version information
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown

# Build using Makefile
RUN make build VERSION=${VERSION} COMMIT=${COMMIT} BUILD_DATE=${BUILD_DATE}

# Stage 2: Runtime image with Ceph libraries
FROM ubuntu:24.04

# Install Ceph runtime libraries (not dev packages)
RUN apt-get update && apt-get install -y \
    librados2 \
    librbd1 \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && apt-get clean

# Create non-root user
RUN useradd -u 65532 -r -g 0 -s /sbin/nologin \
    -c "nonroot user" nonroot

# Copy the binary from builder
COPY --from=ceph-builder /build/bin/mcp-server /bin/mcp-server

# Change ownership and set permissions
RUN chown nonroot:root /bin/mcp-server && \
    chmod 755 /bin/mcp-server

# Run as nonroot user
USER nonroot:root

# Expose HTTP port
EXPOSE 8080

# Set entrypoint and default command
# The MCP server will run in HTTP mode, suitable for Kubernetes
ENTRYPOINT ["/bin/mcp-server"]
CMD ["serve", "--transport", "http", "--host", "0.0.0.0", "--port", "8080"]
