# School Management System

A full-stack school management application with React frontend, Node.js backend, Go PDF service, and PostgreSQL database.

## How to Run

### Prerequisites

- Docker (v20.10 or higher)
- Docker Compose (v2.0 or higher)

### Start the Application

1. **Start all services:**
   ```bash
   docker-compose up --build
   ```

   This will:
   - Build all Docker images
   - Start PostgreSQL database
   - **Automatically seed the database** with initial data on first startup
   - Start backend API (port 5007)
   - Start Go PDF service (port 8080)
   - Start frontend (port 5173)

2. **Run in background:**
   ```bash
   docker-compose up -d --build
   ```

3. **View logs:**
   ```bash
   docker-compose logs -f
   ```

4. **Stop services:**
   ```bash
   docker-compose down
   ```

### Access the Application

- **Frontend**: http://localhost:5173
- **Backend API**: http://localhost:5007/api/v1
- **Go PDF Service**: http://localhost:8080

## Database Seeding

The database is **automatically seeded** when you run Docker Compose for the first time. The SQL files in `seed_db/` are automatically executed to create tables and insert initial data.

To re-seed the database:
```bash
docker-compose down -v
docker-compose up -d
```
