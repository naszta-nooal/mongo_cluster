# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Common Development Commands

Use `task --list` or `task help` to see all available commands.

### MongoDB Cluster Management
- **Start the cluster**: `task up` - Starts a 3-node MongoDB replica set using Docker Compose
- **Stop the cluster**: `task down` - Stops and removes all MongoDB containers
- **Check cluster status**: `task status` - Shows container status and replica set info
- **View logs**: `task logs` - Shows recent logs from all containers
- **Connect to MongoDB**: `task connect` - Opens mongosh shell to primary node
- **Clean up**: `task clean` - Removes containers and cleans up Docker resources

### Testing MongoDB Transactions
- **Go driver v2 test**: `task test-v2` - Full Go test with MongoDB driver v2

### MongoDB Operations
- **Connect to primary node**: `docker exec mongo1 mongosh` (remove -it flag if running non-interactively)
- **Check replica set status**: `docker exec mongo1 mongosh --eval "rs.status()"`
- **Test simple query**: `docker exec mongo1 mongosh --eval "db.version()"`
- **View logs**: `docker-compose logs -f mongo1` (or mongo2, mongo3)
- **Connection string**: `mongodb://localhost:27017,localhost:27018,localhost:27019/?replicaSet=rs0`

### MongoDB Compass Connection
To connect with MongoDB Compass, use one of these connection strings:

**Option 1 - Direct Connection (Recommended)**:
```
mongodb://localhost:27017/?directConnection=true
```

**Option 2 - Full Replica Set** (requires adding hosts to `/etc/hosts`):
1. Add these entries to `/etc/hosts`:
   ```
   127.0.0.1 mongo1
   127.0.0.1 mongo2
   127.0.0.1 mongo3
   ```
2. Use connection string:
   ```
   mongodb://localhost:27017,localhost:27018,localhost:27019/?replicaSet=rs0
   ```

Note: The direct connection option avoids DNS resolution issues with Docker container hostnames.

### Go Development
- **Update dependencies**: `cd testapp && go mod tidy`
- **Download dependencies**: `cd testapp && go mod download`
- **Format code**: `cd testapp && go fmt ./...`

## High-Level Architecture

This project implements a MongoDB replica set testing environment with the following architecture:

### Infrastructure Layer
- **Docker Compose** orchestrates 3 MongoDB instances (v7.0) configured as a replica set
- Nodes run on ports 27017 (mongo1), 27018 (mongo2), and 27019 (mongo3)
- Health checks ensure containers are ready before initialization
- Replica set name: `rs0`
- **Transactions are fully functional** - the replica set is properly configured for ACID transactions

### Initialization Flow
1. Docker Compose starts all MongoDB nodes
2. Health checks wait for each node to be ready
3. `mongo-init` service runs `scripts/init-replica.sh` to configure the replica set
4. Script connects to mongo1 and initiates the replica set with all three members

### Application Layer
- **Go test application** (`testapp/main.go`) demonstrates:
  - Connection to the replica set using the **MongoDB Go driver v2.2.3**
  - Comprehensive transaction testing with account transfer scenario
  - Transaction rollback testing for failed operations
  - Environment variable support for connection URI
  - Proper error handling and logging with v2 API

### Key Architectural Decisions
1. **Replica Set Configuration**: 3-node setup provides high availability and allows testing of failover scenarios
2. **Transaction Testing**: The test app specifically validates MongoDB's multi-document ACID transactions
3. **Connection String**: Uses standard replica set connection string format with all nodes listed
4. **Task Automation**: Taskfile provides simple, discoverable commands for common operations

### Important Considerations
- The initialization script (`scripts/init-replica.sh`) runs automatically when the cluster starts
- Volume mount fix: Uses `./scripts:/scripts` (not `./mongo-init:/scripts`)
- MongoDB data is not persisted between cluster restarts (no volume mounts)
- All MongoDB nodes run without authentication (development only)
- **MongoDB 7.0 is used instead of 8.0** for better compatibility with mongosh and tools

### Troubleshooting
- If transactions fail, ensure the replica set is properly initialized: `docker exec mongo1 mongosh --eval "rs.status()"`
- Check that all 3 nodes are healthy: `docker ps`
- Verify the init script completed: `docker logs mongo_cluster-mongo-init-1`
- Connection issues: Use the full replica set connection string with all 3 nodes

## Update Memory
- Added MongoDB Compass connection instructions with solutions for DNS resolution issues