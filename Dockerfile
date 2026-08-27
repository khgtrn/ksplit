FROM golang:1.26.5-bookworm

# Native dependencies required to compile and run a Fyne desktop application.
RUN apt update \
    && apt install -y --no-install-recommends \
        curl \
        file \
        gcc \
        libgl1-mesa-dev \
        libx11-dev \
        libxcursor-dev \
        libxfixes-dev \
        libxi-dev \
        libxinerama-dev \
        libxrandr-dev \
        libxxf86vm-dev \
        mingw-w64 \
        pkg-config \
        xdg-utils \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /workspace

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN mkdir -p /workspace/bin /go/pkg/mod /root/.cache/go-build /tmp/runtime-root \
    && chmod 0700 /tmp/runtime-root

CMD ["sleep", "infinity"]
