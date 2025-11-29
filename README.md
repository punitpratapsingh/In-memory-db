# 📘 KVStore – A Persistent Key/Value Storage Engine (Go)

A simple, modular, crash-safe persistent **Key/Value storage engine** written in **Go**, using only the Go standard library.

It supports:

- PUT  
- GET  
- DELETE  
- RANGE SCAN  
- BATCH PUT  
- Crash recovery  
- Write-ahead log (WAL)  
- Sorted in-memory index  
- HTTP API  
- Docker support  

---

# 🚀 Features

### 🔹 Persistent Write-Ahead Log (WAL)
All writes are appended to `kv.log`, ensuring durability and crash-safety.

### 🔹 Crash Recovery
On startup the WAL is replayed, rebuilding the index and ensuring consistency.

### 🔹 Low-Latency Reads
An in-memory index provides O(1) key lookup with direct disk read via offset.

### 🔹 Scales Beyond RAM
Only keys + metadata are kept in memory; values stay on disk.

### 🔹 Sorted In-Memory Index
Keys are stored in a lexicographically sorted slice → supports fast binary search.

### 🔹 Range Scans
Efficient lexicographic range queries using sorted key slice.

### 🔹 Batch Writes
Multiple PUT operations written in one WAL append → 10x–100x faster.

### 🔹 Modular Architecture

### 🔹 Curl Requests

### Insert
curl -X POST localhost:8080/put -d '{"key":"city","value":"delhi"}'

### Read
curl localhost:8080/get?key=city

### Delete
curl -X DELETE localhost:8080/delete?key=city

### Range
curl "localhost:8080/range?start=a&end=z"

### Bath
curl -X POST localhost:8080/batch -d '{"items":[{"key":"a","value":"1"},{"key":"b","value":"2"}]}'

### Instruction to run locally

Build

docker build -t kvstore .


Run

docker run -p 8080:8080 -v $(pwd)/data:/app/data kvstore








