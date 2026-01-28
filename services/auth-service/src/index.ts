import express from 'express';
import cors from 'cors';
import helmet from 'helmet';
import dotenv from 'dotenv';
import { pool } from './config/database';
import { redis } from './config/redis-client';

dotenv.config();

const app = express();
const PORT = process.env.PORT || 3001;

// Middleware
app.use(helmet());
app.use(cors({
    origin: process.env.CORS_ORIGIN || 'http://localhost:3000',
    credentials: true,
}));
app.use(express.json());
app.use(express.urlencoded({ extended: true }));

// Health check endpoint
app.get('/health', async (req, res) => {
    try {
        // Check database
        await pool.query('SELECT 1');

        // Check Redis
        await redis.ping();

        res.json({
            status: 'healthy',
            service: 'auth-service',
            timestamp: new Date().toISOString(),
            dependencies: {
                database: 'connected',
                redis: 'connected',
            },
        });
    } catch (error) {
        res.status(503).json({
            status: 'unhealthy',
            error: error instanceof Error ? error.message : 'Unknown error',
        });
    }
});

// Routes
app.get('/', (req, res) => {
    res.json({ message: 'Auth Service API v1.0' });
});

// Start server
app.listen(PORT, () => {
    console.log(`🚀 Auth Service running on port ${PORT}`);
});

// Graceful shutdown
process.on('SIGTERM', async () => {
    console.log('SIGTERM signal received: closing HTTP server');
    await pool.end();
    await redis.quit();
    process.exit(0);
});