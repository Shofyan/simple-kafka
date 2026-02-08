# Kafka Pub/Sub System

A simple pub/sub system using Apache Kafka with Go. The producer publishes user data to Kafka, and the consumer consumes the messages and stores them in SQLite.

## Project Structure

```
kafka-pubsub/
├── producer/              # Kafka producer service
│   ├── main.go           # Producer logic - publishes user data to Kafka
│   ├── go.mod            # Producer module dependencies
│   ├── go.sum            # Producer lock file
│   └── Dockerfile        # Container image for producer
├── consumer/              # Kafka consumer service
│   ├── main.go           # Consumer logic - reads from Kafka and stores in SQLite
│   ├── go.mod            # Consumer module dependencies
│   ├── go.sum            # Consumer lock file
│   ├── Dockerfile        # Container image for consumer
│   └── users.db          # SQLite database
├── docker-compose.yaml   # Multi-container setup (Zookeeper, Kafka, init)
├── go.mod               # Root module file
├── go.sum               # Root module lock file
└── .gitignore           # Git ignore rules
```

## Services

- **Kafka Broker**: Handles pub/sub messaging (port 9092 internal, 29092 external)
- **Zookeeper**: Manages Kafka cluster (port 2181)
- **Producer**: Publishes user objects to the `user-created` topic
- **Consumer**: Subscribes to `user-created` topic and stores messages in SQLite

## Prerequisites

- Go 1.22 or later
- Docker and Docker Compose
- Or locally: Apache Kafka and Zookeeper running

## How to Run

### Using Docker Compose (Recommended)

1. **Start all services**:
   ```bash
   docker compose up --build
   ```

   This will:
   - Start Zookeeper
   - Start Kafka broker
   - Create the `user-created` topic
   - Build and start the producer
   - Build and start the consumer

2. **View logs**:
   ```bash
   docker compose logs -f
   ```

3. **Stop services**:
   ```bash
   docker compose down
   ```

### Running Locally

1. **Start Kafka (if not using Docker)**:
   - Ensure Kafka broker is running on `localhost:9092`
   - Create topic: `user-created`

2. **Run Producer**:
   ```bash
   cd producer
   go run main.go
   ```

3. **Run Consumer** (in another terminal):
   ```bash
   cd consumer
   go run main.go
   ```

### Environment Variables

- `KAFKA_BROKER`: Kafka broker address (default: `localhost:9092`)

Set via:
```bash
export KAFKA_BROKER="kafka:9092"  # Docker
export KAFKA_BROKER="localhost:9092"  # Local
```

## Technologies

- **Language**: Go 1.22
- **Message Queue**: Apache Kafka
- **Database**: SQLite
- **Container**: Docker & Docker Compose

## Dependencies

- `github.com/segmentio/kafka-go` - Kafka client for Go
- `github.com/mattn/go-sqlite3` - SQLite driver (consumer only)

## Notes

- The producer sends a sample user message to Kafka
- The consumer listens to the `user-created` topic and stores messages in `users.db`
- Each service runs in its own container with proper health checks and restart policies
