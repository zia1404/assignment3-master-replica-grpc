# Assignment 3 – Distributed Key-Value Store with Replication (Go + gRPC)

## Overview

This project implements a **distributed key-value store** using a **Master–Replica architecture**.  
Clients interact only with the **Master** via an HTTP REST API.  
The Master persists data locally and **replicates all writes to multiple Replicas using gRPC**.

The goal of this assignment is to demonstrate:
- Distributed state replication  
- Fault tolerance  
- gRPC-based internal communication  
- Persistent storage  

---

## System Architecture

Client → HTTP → Master → gRPC → Replica 1  
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;→ gRPC → Replica 2  

The Master node coordinates all writes and ensures that every Replica receives the same data.

---

## Components

| Component | Description |
|--------|-------------|
| Master | Handles HTTP client requests and coordinates replication |
| Replica | Stores replicated data received via gRPC |
| gRPC | Internal communication protocol |
| JSON Store | Each node stores its data in a JSON file |

---

## Ports

| Service | Port |
|--------|------|
| Master HTTP API | 8080 |
| Replica 1 gRPC | 9091 |
| Replica 2 gRPC | 9092 |

---

## Persistent Storage

Each node stores data on disk:

| Node | File |
|------|------|
| Master | `store_master.json` |
| Replica 1 | `store_replica1.json` |
| Replica 2 | `store_replica2.json` |

Data is preserved even after restarting the processes.

---

## Replication Mechanism

1. Client sends PUT request to the Master  
2. Master stores the value locally  
3. Master sends a gRPC `ReplicatePut` request to all Replicas  
4. Each Replica writes the value to its own store  
5. Master returns success to the client  

This ensures **strong consistency**.

---

## How to Run

To start the entire system:

```bash
make run