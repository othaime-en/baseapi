#!/bin/bash

echo "🚀 Starting Personal API Gateway Development Environment"

# Start infrastructure
echo "Starting Docker containers..."
cd infrastructure/docker
docker-compose -f docker-compose.dev.yml up -d
cd ../..

# Wait for services
echo "Waiting for services to be ready..."
sleep 5

# Start Auth Service
echo "Starting Auth Service..."
cd services/auth-service
npm run dev &
AUTH_PID=$!
cd ../..

# Start Data Normalizer
echo "Starting Data Normalizer..."
cd services/data-normalizer
go run cmd/server/main.go &
NORM_PID=$!
cd ../..

# Start Analytics Service
echo "Starting Analytics Service..."
cd services/analytics-service
source venv/bin/activate
python app/main.py &
ANALYTICS_PID=$!
cd ../..

# Start API Gateway
echo "Starting API Gateway..."
cd services/api-gateway
npm run dev &
GATEWAY_PID=$!
cd ../..

echo "✅ All services started!"
echo "API Gateway: http://localhost:3000"
echo "Auth Service: http://localhost:3001"
echo "Data Normalizer: http://localhost:3003"
echo "Analytics Service: http://localhost:3004"
echo "RabbitMQ UI: http://localhost:15672"

# Cleanup function
cleanup() {
    echo "Stopping all services..."
    kill $AUTH_PID $NORM_PID $ANALYTICS_PID $GATEWAY_PID
    cd infrastructure/docker
    docker-compose -f docker-compose.dev.yml down
    exit 0
}

trap cleanup SIGINT SIGTERM

# Keep script running
wait