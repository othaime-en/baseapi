import { Pool } from 'pg';
import dotenv from 'dotenv';

dotenv.config();

export const pool = new Pool({
    host: process.env.DB_HOST || 'localhost',
    port: parseInt(process.env.DB_PORT || '5432'),
    database: process.env.DB_NAME || 'api_gateway_dev',
    user: process.env.DB_USER || 'api_gateway_user',
    password: process.env.DB_PASSWORD || 'your_secure_password',
    max: 20,
    idleTimeoutMillis: 30000,
    connectionTimeoutMillis: 2000,
});

pool.on('connect', () => {
    console.log('✅ Database connected');
});

pool.on('error', (err: any) => {
    console.error('❌ Unexpected database error:', err);
    process.exit(-1);
});