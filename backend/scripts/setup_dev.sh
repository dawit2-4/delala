#!/bin/bash
set -e

echo "🚀 Setting up Delala Backend development environment..."

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if running as root
if [[ $EUID -eq 0 ]]; then
   echo -e "${RED}This script should not be run as root${NC}"
   exit 1
fi

# Detect OS
if [[ "$OSTYPE" == "linux-gnu"* ]]; then
    OS="linux"
elif [[ "$OSTYPE" == "darwin"* ]]; then
    OS="macos"
else
    echo -e "${RED}Unsupported OS: $OSTYPE${NC}"
    exit 1
fi

echo -e "${YELLOW}Detected OS: $OS${NC}"

# Install dependencies
install_deps() {
    echo -e "${YELLOW}Installing system dependencies...${NC}"

    if [[ "$OS" == "linux" ]]; then
        if command -v apt-get &> /dev/null; then
            sudo apt-get update
            sudo apt-get install -y \
                build-essential cmake git libpq-dev libssl-dev libsodium-dev \
                nlohmann-json3-dev libfmt-dev pkg-config curl
        elif command -v dnf &> /dev/null; then
            sudo dnf install -y \
                gcc-c++ cmake git libpq-devel openssl-devel libsodium-devel \
                nlohmann-json-devel fmt-devel pkg-config curl
        elif command -v pacman &> /dev/null; then
            sudo pacman -S --needed \
                base-devel cmake git postgresql-libs openssl libsodium \
                nlohmann-json fmt pkg-config curl
        else
            echo -e "${RED}Unsupported package manager${NC}"
            exit 1
        fi
    elif [[ "$OS" == "macos" ]]; then
        if ! command -v brew &> /dev/null; then
            echo -e "${RED}Homebrew not found. Please install Homebrew first.${NC}"
            exit 1
        fi
        brew install cmake git postgresql libsodium nlohmann-json fmt pkg-config curl
    fi
}

# Build and install Drogon
install_drogon() {
    echo -e "${YELLOW}Building and installing Drogon...${NC}"

    cd /tmp
    if [[ -d "drogon" ]]; then
        rm -rf drogon
    fi
    git clone https://github.com/drogonframework/drogon.git
    cd drogon
    git submodule update --init
    mkdir build && cd build
    cmake .. -DCMAKE_BUILD_TYPE=Release
    make -j$(nproc)
    sudo make install
    sudo ldconfig
    cd /tmp
    rm -rf drogon
}

# Build and install jwt-cpp
install_jwt_cpp() {
    echo -e "${YELLOW}Building and installing jwt-cpp...${NC}"

    cd /tmp
    if [[ -d "jwt-cpp" ]]; then
        rm -rf jwt-cpp
    fi
    git clone https://github.com/Thalhammer/jwt-cpp.git
    cd jwt-cpp
    mkdir build && cd build
    cmake .. -DCMAKE_BUILD_TYPE=Release
    make -j$(nproc)
    sudo make install
    cd /tmp
    rm -rf jwt-cpp
}

# Setup PostgreSQL
setup_postgres() {
    echo -e "${YELLOW}Setting up PostgreSQL...${NC}"

    if [[ "$OS" == "linux" ]]; then
        if ! systemctl is-active --quiet postgresql; then
            sudo systemctl start postgresql
            sudo systemctl enable postgresql
        fi
    elif [[ "$OS" == "macos" ]]; then
        if ! brew services list | grep -q "postgresql.*started"; then
            brew services start postgresql
        fi
    fi

    # Create database and user
    sleep 2
    sudo -u postgres psql -c "CREATE USER delala_user WITH PASSWORD 'delala_password';" 2>/dev/null || true
    sudo -u postgres psql -c "CREATE DATABASE delala_test OWNER delala_user;" 2>/dev/null || true
    sudo -u postgres psql -c "CREATE DATABASE delala OWNER delala_user;" 2>/dev/null || true
    sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE delala_test TO delala_user;" 2>/dev/null || true
    sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE delala TO delala_user;" 2>/dev/null || true
}

# Build project
build_project() {
    echo -e "${YELLOW}Building Delala Backend...${NC}"

    cd "$(dirname "$0")/../.."
    mkdir -p build
    cd build
    cmake .. -DCMAKE_BUILD_TYPE=Debug
    make -j$(nproc)

    echo -e "${GREEN}Build successful!${NC}"
    echo -e "Run the server with: ${YELLOW}./build/delala-backend${NC}"
}

# Run tests
run_tests() {
    echo -e "${YELLOW}Running tests...${NC}"

    cd "$(dirname "$0")/../.."
    if [[ -f "build/run_tests" ]]; then
        ./build/run_tests
    else
        echo -e "${RED}Test executable not found. Run build first.${NC}"
        exit 1
    fi
}

# Main menu
show_menu() {
    echo ""
    echo "Select an option:"
    echo "  1) Full setup (install deps, build Drogon, jwt-cpp, setup PostgreSQL, build project)"
    echo "  2) Install dependencies only"
    echo "  3) Build Drogon only"
    echo "  4) Build jwt-cpp only"
    echo "  5) Setup PostgreSQL only"
    echo "  6) Build project only"
    echo "  7) Run tests"
    echo "  8) Exit"
    echo ""
    read -p "Enter choice [1-8]: " choice

    case $choice in
        1)
            install_deps
            install_drogon
            install_jwt_cpp
            setup_postgres
            build_project
            ;;
        2)
            install_deps
            ;;
        3)
            install_drogon
            ;;
        4)
            install_jwt_cpp
            ;;
        5)
            setup_postgres
            ;;
        6)
            build_project
            ;;
        7)
            run_tests
            ;;
        8)
            echo "Exiting..."
            exit 0
            ;;
        *)
            echo -e "${RED}Invalid option${NC}"
            show_menu
            ;;
    esac
}

# Run menu
show_menu

echo -e "${GREEN}Done!${NC}"