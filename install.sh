#!/bin/bash

# GitDock Installation Script for Ubuntu/Debian
# This script installs GitDock and its dependencies

set -e

echo "======================================"
echo "GitDock Installation Script"
echo "======================================"
echo ""

# Check if running as root
if [ "$EUID" -eq 0 ]; then
   echo "Please do not run this script as root"
   exit 1
fi

# Detect OS
if [ -f /etc/os-release ]; then
    . /etc/os-release
    OS=$NAME
else
    echo "Cannot detect OS"
    exit 1
fi

echo "Detected OS: $OS"
echo ""

# Install dependencies based on OS
install_dependencies() {
    echo "Installing dependencies..."

    if [[ "$OS" == *"Ubuntu"* ]] || [[ "$OS" == *"Debian"* ]]; then
        sudo apt-get update
        sudo apt-get install -y build-essential pkg-config libgit2-dev git wget
    elif [[ "$OS" == *"Alpine"* ]]; then
        sudo apk add --no-cache gcc musl-dev libgit2-dev pkgconfig git wget
    else
        echo "Unsupported OS. Please install dependencies manually:"
        echo "  - build-essential (gcc, make)"
        echo "  - pkg-config"
        echo "  - libgit2-dev"
        exit 1
    fi
}

# Install Go
install_go() {
    echo "Checking Go installation..."

    if command -v go &> /dev/null; then
        GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
        echo "Go is already installed (version $GO_VERSION)"
    else
        echo "Installing Go 1.21..."
        GO_VERSION="1.21.6"
        wget -q https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz
        sudo rm -rf /usr/local/go
        sudo tar -C /usr/local -xzf go${GO_VERSION}.linux-amd64.tar.gz
        rm go${GO_VERSION}.linux-amd64.tar.gz

        # Add to PATH
        echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
        export PATH=$PATH:/usr/local/go/bin

        echo "Go installed successfully"
    fi
}

# Install PostgreSQL
install_postgresql() {
    echo ""
    read -p "Do you want to install PostgreSQL? (y/n) " -n 1 -r
    echo

    if [[ $REPLY =~ ^[Yy]$ ]]; then
        if [[ "$OS" == *"Ubuntu"* ]] || [[ "$OS" == *"Debian"* ]]; then
            sudo apt-get install -y postgresql postgresql-contrib

            # Start PostgreSQL
            sudo systemctl start postgresql
            sudo systemctl enable postgresql

            echo "PostgreSQL installed successfully"
            echo "Creating database and user..."

            # Create database and user
            sudo -u postgres psql -c "CREATE DATABASE gitdock;" 2>/dev/null || echo "Database already exists"
            sudo -u postgres psql -c "CREATE USER gitdock WITH PASSWORD 'gitdock_password';" 2>/dev/null || echo "User already exists"
            sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE gitdock TO gitdock;"

            echo "PostgreSQL setup complete"
        fi
    fi
}

# Clone and build GitDock
build_gitdock() {
    echo ""
    echo "Building GitDock..."

    # Download dependencies
    go mod download

    # Build
    CGO_ENABLED=1 go build -o gitdock ./cmd/server

    echo "GitDock built successfully!"
}

# Setup configuration
setup_config() {
    echo ""
    echo "Setting up configuration..."

    if [ ! -f config.yaml ]; then
        cp config.yaml.example config.yaml
        echo "Configuration file created: config.yaml"
        echo "Please edit config.yaml with your settings before running GitDock"
    else
        echo "Configuration file already exists"
    fi
}

# Create systemd service
create_service() {
    echo ""
    read -p "Do you want to create a systemd service? (y/n) " -n 1 -r
    echo

    if [[ $REPLY =~ ^[Yy]$ ]]; then
        SERVICE_FILE="/etc/systemd/system/gitdock.service"
        CURRENT_DIR=$(pwd)
        CURRENT_USER=$(whoami)

        sudo tee $SERVICE_FILE > /dev/null <<EOF
[Unit]
Description=GitDock Server
After=network.target postgresql.service

[Service]
Type=simple
User=$CURRENT_USER
WorkingDirectory=$CURRENT_DIR
ExecStart=$CURRENT_DIR/gitdock
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

        sudo systemctl daemon-reload
        sudo systemctl enable gitdock

        echo "Systemd service created"
        echo "Start with: sudo systemctl start gitdock"
        echo "Check status: sudo systemctl status gitdock"
        echo "View logs: sudo journalctl -u gitdock -f"
    fi
}

# Main installation flow
main() {
    install_dependencies
    install_go
    install_postgresql
    build_gitdock
    setup_config
    create_service

    echo ""
    echo "======================================"
    echo "Installation Complete!"
    echo "======================================"
    echo ""
    echo "Next steps:"
    echo "1. Edit config.yaml with your database credentials and JWT secret"
    echo "2. Run: ./gitdock"
    echo "   Or: sudo systemctl start gitdock (if you created the service)"
    echo "3. Access the API at http://localhost:8080"
    echo ""
    echo "For more information, see README.md"
}

# Run main function
main
