# Printer Status Checker API

REST API Go untuk mengecek status printer menggunakan Windows API (winspool.drv).

## Fitur

- REST API untuk mengecek status printer
- Menampilkan daftar semua printer (local, network, shared)
- Menampilkan status detail setiap printer
- Menampilkan informasi printer (nama, port, driver, lokasi, dll)
- Menampilkan jumlah job dalam queue
- Endpoint untuk mendapatkan printer berdasarkan nama

## Build

```bash
go mod tidy
go build -o printer-api.exe
```

## Run

```bash
./printer-api.exe
```

atau

```bash
go run main.go
```

Server akan berjalan di `http://localhost:8080`

## API Endpoints

### 1. Health Check
```
GET /health
```

Response:
```json
{
  "status": "ok",
  "service": "printer-status-api"
}
```

### 2. Get All Printers
```
GET /api/printers
```

Response:
```json
{
  "success": true,
  "count": 2,
  "printers": [
    {
      "name": "HP LaserJet",
      "port": "USB001",
      "driver": "HP Universal Printing PCL 6",
      "location": "Office",
      "status": "READY",
      "status_code": 0,
      "status_flags": ["READY"],
      "jobs_in_queue": 0,
      "average_ppm": 0,
      "attributes": 0,
      "priority": 1,
      "default_priority": 1
    }
  ]
}
```

### 3. Get Printer by Name
```
GET /api/printers/:name
```

Example:
```
GET /api/printers/HP%20LaserJet
```

Response:
```json
{
  "success": true,
  "printer": {
    "name": "HP LaserJet",
    "port": "USB001",
    "driver": "HP Universal Printing PCL 6",
    "status": "READY",
    "status_code": 0,
    "status_flags": ["READY"],
    "jobs_in_queue": 0
  }
}
```

### 4. Root Endpoint
```
GET /
```

Menampilkan informasi API dan daftar endpoints.

## Status Printer

Status printer dapat berupa:
- READY
- PAUSED
- ERROR
- OFFLINE
- PRINTING
- PAPER_OUT
- PAPER_JAM
- TONER_LOW
- DOOR_OPEN
- dan lainnya

## Contoh Penggunaan

### Menggunakan curl

```bash
# Get all printers
curl http://localhost:8080/api/printers

# Get specific printer
curl http://localhost:8080/api/printers/HP%20LaserJet

# Health check
curl http://localhost:8080/health
```

### Menggunakan PowerShell

```powershell
# Get all printers
Invoke-RestMethod -Uri "http://localhost:8080/api/printers" -Method Get

# Get specific printer
Invoke-RestMethod -Uri "http://localhost:8080/api/printers/HP%20LaserJet" -Method Get
```

## Catatan

- Program ini hanya berjalan di Windows karena menggunakan Windows API
- Server default berjalan di port 8080
- API mendukung CORS untuk penggunaan dari web browser

