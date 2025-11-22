#!/bin/bash
# GitDock Quick Start Script

echo "================================"
echo "GitDock Quick Start Script"
echo "================================"
echo ""

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

echo "✅ Docker and Docker Compose are installed"
echo ""

# Start services
echo "Starting GitDock services..."
docker-compose up -d

echo ""
echo "Waiting for services to be ready..."
sleep 5

# Check health
echo ""
echo "Checking service health..."
if curl -s http://localhost:8080/health > /dev/null; then
    echo "✅ Backend is running at http://localhost:8080"
else
    echo "❌ Backend is not responding. Check logs with: docker-compose logs"
    exit 1
fi

echo ""
echo "================================"
echo "✅ GitDock is ready!"
echo "================================"
echo ""
echo "Backend API: http://localhost:8080"
echo ""
echo "Next steps:"
echo "1. Create a user:"
echo "   curl -X POST http://localhost:8080/api/v1/auth/register \\"
echo "     -H \"Content-Type: application/json\" \\"
echo "     -d '{\"username\":\"admin\",\"email\":\"admin@example.com\",\"password\":\"admin123\",\"full_name\":\"Admin\"}'"
echo ""
echo "2. For frontend development:"
echo "   cd web && npm install && npm run dev"
echo ""
echo "3. View logs:"
echo "   docker-compose logs -f"
echo ""
echo "4. Stop services:"
echo "   docker-compose down"
echo ""
