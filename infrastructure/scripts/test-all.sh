#!/bin/bash

echo "Testing all services..."

# API Gateway
echo "1. Testing API Gateway..."
curl -s http://localhost:3000/health | jq

# Auth Service
echo "2. Testing Auth Service..."
curl -s http://localhost:3001/health | jq

# Data Normalizer
echo "3. Testing Data Normalizer..."
curl -s http://localhost:3003/health | jq

# Analytics Service
echo "4. Testing Analytics Service..."
curl -s http://localhost:3004/health | jq

# Database
echo "5. Testing Database..."
psql -U api_gateway_user -d api_gateway_dev -h localhost -c "SELECT 1;"

# Redis
echo "6. Testing Redis..."
redis-cli ping

# RabbitMQ
echo "7. Testing RabbitMQ..."
curl -s -u admin:admin123 http://localhost:15672/api/overview | jq '.rabbitmq_version'

echo "✅ All tests complete!"