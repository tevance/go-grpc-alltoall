docker compose up --build

# 🕸️ All-to-All gRPC Message Exchange (Go)

A simple distributed system where every node sends messages to every other node over gRPC.
Built in Go, containerized with Docker.

---

## 📦 Features
- Each node acts as both **server** and **client**
- All nodes exchange 2 messages with every peer
- Configuration file defines IP and ports
- Easily runs inside Docker containers

---

## 🧩 Project Structure

docker compose build --no-cache
docker compose build

docker logs -f node1
docker logs -f node2
docker logs -f node3

Detached Mode
If you want it to run in the background:
docker compose up -d

docker compose down

Clean Old Containers and Images
If Docker complains about existing containers or networks, clean up:
docker compose down -v --rmi all