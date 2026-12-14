
# ============================================================
# BUILD STAGE
# ============================================================
FROM ubuntu:24.04 AS builder

ENV DEBIAN_FRONTEND=noninteractive

# ============================================================
# INSTALL BUILD DEPENDENCIES
# ============================================================
RUN apt-get update && apt-get install -y \
    build-essential \
    cmake \
    git \
    pkg-config \
    ca-certificates \
    libpq-dev \
    libssl-dev \
    libsodium-dev \
    nlohmann-json3-dev \
    libfmt-dev \
    libjsoncpp-dev \
    uuid-dev \
    zlib1g-dev \
    && rm -rf /var/lib/apt/lists/*

# ============================================================
# VERIFY DEPENDENCIES
# ============================================================
RUN pkg-config --modversion libpq && \
    pkg-config --modversion libsodium && \
    pkg-config --modversion openssl && \
    pkg-config --modversion nlohmann_json

# ============================================================
# BUILD AND INSTALL DROGON
# ============================================================
WORKDIR /opt

RUN git clone --recursive https://github.com/drogonframework/drogon.git

RUN cd /opt/drogon && \
    cmake -S . -B build \
        -DCMAKE_BUILD_TYPE=Release \
        -DBUILD_TESTING=OFF \
    && cmake --build build -j$(nproc) \
    && cmake --install build \
    && ldconfig

# ============================================================
# BUILD AND INSTALL JWT-CPP
# ============================================================
RUN git clone https://github.com/Thalhammer/jwt-cpp.git /opt/jwt-cpp

RUN cmake -S /opt/jwt-cpp -B /opt/jwt-cpp/build \
        -DCMAKE_BUILD_TYPE=Release \
    && cmake --build /opt/jwt-cpp/build -j$(nproc) \
    && cmake --install /opt/jwt-cpp/build

# ============================================================
# BUILD DELALA BACKEND
# ============================================================
WORKDIR /app

COPY CMakeLists.txt .
COPY config.json .
COPY src/ src/

RUN cmake -S . -B build \
        -DCMAKE_BUILD_TYPE=Release \
        -DBUILD_TESTING=OFF \
    && cmake --build build -j$(nproc)

# ============================================================
# RUNTIME STAGE
# ============================================================
FROM ubuntu:24.04 AS runtime

ENV DEBIAN_FRONTEND=noninteractive

# ============================================================
# INSTALL RUNTIME DEPENDENCIES
# ============================================================
RUN apt-get update && apt-get install -y \
    libpq5 \
    libssl3 \
    libsodium23 \
    libfmt9 \
    libjsoncpp25 \
    libuuid1 \
    zlib1g \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# ============================================================
# COPY DROGON SHARED LIBRARIES
# ============================================================
COPY --from=builder /usr/local/lib/libdrogon.so* /usr/local/lib/
COPY --from=builder /usr/local/lib/libtrantor.so* /usr/local/lib/

# ============================================================
# REGISTER SHARED LIBRARIES
# ============================================================
RUN ldconfig

# ============================================================
# CREATE NON-ROOT USER
# ============================================================
RUN groupadd --system delala && \
    useradd --system \
        --gid delala \
        --create-home \
        --home-dir /home/delala \
        delala

# ============================================================
# APPLICATION SETUP
# ============================================================
WORKDIR /app

COPY --from=builder /app/build/delala-backend /app/delala-backend
COPY --from=builder /app/config.json /app/config.json

RUN chown -R delala:delala /app

# ============================================================
# SECURITY
# ============================================================
USER delala

# ============================================================
# PORT
# ============================================================
EXPOSE 8080

# ============================================================
# START APPLICATION
# ============================================================
ENTRYPOINT ["./delala-backend"]
