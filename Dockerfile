# Build stage
FROM ubuntu:22.04 AS builder

# Install build dependencies for MeCab
RUN apt-get update && apt-get install -y \
    build-essential \
    curl \
    git \
    wget \
    make \
    && rm -rf /var/lib/apt/lists/*

# Copy and install MeCab from local source
COPY mecab-0.996.tar.gz /tmp/
RUN cd /tmp && \
    tar zxf mecab-0.996.tar.gz && \
    cd mecab-0.996 && \
    ./configure --enable-utf8-only && \
    make && \
    make install && \
    cd /tmp && \
    rm -rf mecab-0.996 mecab-0.996.tar.gz

# Install MeCab IPA dictionary from local source
COPY mecab-ipadic-2.7.0-20070610.tar.gz /tmp/
RUN cd /tmp && \
    tar zxf mecab-ipadic-2.7.0-20070610.tar.gz && \
    cd mecab-ipadic-2.7.0-20070610 && \
    export LD_LIBRARY_PATH=/usr/local/lib:$LD_LIBRARY_PATH && \
    ./configure --with-charset=utf8 && \
    make && \
    make install && \
    cd /tmp && \
    rm -rf mecab-ipadic-2.7.0-20070610 mecab-ipadic-2.7.0-20070610.tar.gz

# Add MeCab libraries to library path
ENV LD_LIBRARY_PATH=/usr/local/lib
ENV PATH=/usr/local/bin:$PATH

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN curl -OL https://go.dev/dl/go1.24.2.linux-amd64.tar.gz && \
    tar -C /usr/local -xzf go1.24.2.linux-amd64.tar.gz && \
    rm go1.24.2.linux-amd64.tar.gz && \
    /usr/local/go/bin/go mod download && \
    rm -rf /var/lib/apt/lists/*

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux /usr/local/go/bin/go build -o mecab-service .

# Runtime stage
FROM ubuntu:22.04

# Install runtime dependencies for MeCab and application
RUN apt-get update && apt-get install -y \
    ca-certificates \
    curl \
    && rm -rf /var/lib/apt/lists/*

# Copy MeCab libraries, binaries, dictionaries and config from builder
COPY --from=builder /usr/local/bin/mecab /usr/local/bin/mecab
COPY --from=builder /usr/local/lib/libmecab.so.2 /usr/local/lib/libmecab.so.2
COPY --from=builder /usr/local/lib/libmecab.so /usr/local/lib/libmecab.so
COPY --from=builder /usr/local/lib/mecab/ /usr/local/lib/mecab/
COPY --from=builder /usr/local/etc/mecabrc /usr/local/etc/mecabrc

# Set library path and MeCab configuration
ENV LD_LIBRARY_PATH=/usr/local/lib
ENV PATH=/usr/local/bin:$PATH
ENV MECABRC=/usr/local/etc/mecabrc

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/mecab-service .

# Create logs directory
RUN mkdir -p logs

# Set environment variables
ENV PORT=8081
ENV LOG_LEVEL=info

# Expose the port
EXPOSE 8081

# Health check
HEALTHCHECK --interval=30s --timeout=10s --retries=3 \
  CMD curl -f http://localhost:8081/health || exit 1

# Command to run the application
CMD ["./mecab-service"]