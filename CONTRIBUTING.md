## Useful Commands

### Start the database

\`\`\`bash
docker compose up -d
\`\`\`

### Stop the database (keeps data)

\`\`\`bash
docker compose down
\`\`\`

### Stop and wipe all data (fresh start)

\`\`\`bash
docker compose down -v
\`\`\`

### Run migrations

\`\`\`bash
docker exec -i job-queue-db psql -U jobqueue -d jobqueue < migrations/001_create_jobs.sql
\`\`\`

### Connect to the database (interactive shell)

\`\`\`bash
docker exec -it job-queue-db psql -U jobqueue -d jobqueue
\`\`\`

### View data inside the `jobs` table

\`\`\`sql
-- All rows
SELECT \* FROM jobs;

-- Readable/vertical format (good for wide columns like payload)
\x
SELECT \* FROM jobs;

-- Only specific columns
SELECT id, type, status, attempts FROM jobs;

-- Most recent jobs first
SELECT id, type, status FROM jobs ORDER BY created_at DESC LIMIT 10;

-- Count jobs by status (same query used by the /stats endpoint)
SELECT status, COUNT(\*) FROM jobs GROUP BY status;
\`\`\`

### One-liner query without entering psql interactively

\`\`\`bash
docker exec -it job-queue-db psql -U jobqueue -d jobqueue -c "SELECT \* FROM jobs;"
\`\`\`
