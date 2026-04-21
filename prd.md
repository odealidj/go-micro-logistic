# Product Requirements Document (PRD) & Technical Design
**Project**: Go Microservices Logistics System
**Version**: 1.7

## 1. Executive Summary
Proyek ini bertujuan untuk membangun sistem microservices tingkat lanjut (*enterprise-grade*) untuk manajemen logistik pengiriman barang. Sistem ini mensimulasikan alur pengiriman paket secara *end-to-end* (dari pembuatan resi hingga pelacakan) dengan arsitektur hibrida: **gRPC** untuk komunikasi *synchronous*, **RabbitMQ** untuk komunikasi *asynchronous*, dan dilindungi oleh prinsip *Resilient System* tertinggi (*Circuit Breaker*, *Health Probes*, & *API Gateway*).

Pembaruan pada iterasi ini mengunci keseluruhan arsitektur standar industri, mencakup framework yang *robust*, komunikasi antar-layanan, keamanan, persistensi data, *tracing*, penanganan kegagalan (*fault tolerance*), dan pengujian terstruktur.

## 2. Tech Stack & Architecture
Sistem ini menggunakan teknologi berikut:
- **Programming Language**: Go (Golang)
- **Web Framework**: Echo Framework (REST API untuk komunikasi Client-to-Service)
- **API Gateway**: Custom Go Reverse Proxy / KrakenD (Sebagai Pintu Masuk Tunggal)
- **RPC Framework**: gRPC & Protocol Buffers (Komunikasi *Synchronous* internal)
- **Message Broker**: RabbitMQ (Komunikasi *Asynchronous* internal)
- **Database**: PostgreSQL (Pola *Database-per-Service*)
- **Caching & Session Management**: Redis (Penyimpanan JWT & Distributed Rate Limiting)
- **Logging**: Structured JSON Logger *via Stdout* dengan *Correlation ID*.

## 3. Key Technical Requirements
Berikut adalah 13 poin implementasi teknis utama:

1. **Echo Framework**: Melayani antarmuka REST API JSON.
2. **PostgreSQL (Database-per-Service)**: Skema terisolasi untuk tiap *service*.
3. **Stateful JWT via Redis**: Sesi token tersentralisasi dengan kapabilitas *Force Logout*.
4. **User Management Service**: Mengelola autentikasi *user*.
5. **Distributed Rate Limiting via Redis**: Mencegah *spam request* API secara terpusat.
6. **Goroutines & Channels**: Implementasi *Worker Pool* untuk tugas paralel asinkron.
7. **Graceful Shutdown**: Penghentian aman dan bertahap saat menerima OS Signal (`SIGINT`/`SIGTERM`).
8. **Idempotent Consumers**: Pencegahan *double processing* pada RabbitMQ.
9. **Distributed Tracing & Centralized Logging**: Penyematan *Trace ID / Correlation ID* unik (UUID) ke HTTP, RabbitMQ, dan gRPC Header. Berbasis *12-Factor App* (print ke *Stdout*) dan diagregasi ke Grafana Loki untuk kemudahan *debugging*.
10. **gRPC (Synchronous Communication)**: Penggunaan gRPC untuk kebutuhan jawaban instan (Contoh: Validasi otorisasi lintas service).
11. **API Gateway (Single Entry Point)**: Satu gerbang terpusat. Klien (Frontend) cukup menembak port API Gateway, dan Gateway akan bertindak sebagai *Router* untuk mengarahkan ke microservice yang tepat di belakangnya.
12. **Circuit Breaker (Fail-Fast)**: Klien gRPC akan dibungkus dengan *Circuit Breaker*. Jika *service* target sedang *down* atau sangat lambat, arus akan "diputus" secara otomatis agar request tidak tertahan (*hang*) yang bisa menyebabkan matinya seluruh ekosistem (*Cascading Failure*).
13. **Health Check Probes (Liveness & Readiness)**: Tiap service mengekspos endpoint `GET /health` yang akan melakukan *ping* ke DB. Hal ini krusial agar *Docker* tahu status kesehatan tiap *container*.

## 4. Entity Relationship Diagram (ERD) & Skema Database
Setiap service memiliki database / skemanya sendiri. Relasi lintas-database bersifat logikal.

```mermaid
erDiagram
    %% USER DB
    namespace user_db {
        USERS {
            uuid id PK
            string name
            string email UK
            string password_hash
            string role "admin, customer"
            datetime created_at
            datetime updated_at
        }
    }

    %% SHIPMENT DB
    namespace shipment_db {
        SHIPMENTS {
            uuid id PK
            uuid user_id FK "Ref to USERS (Logis)"
            string sender_name
            string receiver_name
            string receiver_address
            float weight
            string status "CREATED, ASSIGNED, DELAYED"
            datetime created_at
            datetime updated_at
        }
    }

    %% FLEET DB
    namespace fleet_db {
        COURIERS {
            uuid id PK
            string name
            string status "AVAILABLE, ON_DUTY"
            datetime created_at
        }
        ASSIGNMENTS {
            uuid id PK
            uuid shipment_id FK "Ref to SHIPMENTS (Logis)"
            uuid courier_id FK
            string status "ASSIGNED, COMPLETED"
            datetime assigned_at
        }
        COURIERS ||--o{ ASSIGNMENTS : "mempunyai"
    }

    %% TRACKING DB
    namespace tracking_db {
        TRACKINGS {
            uuid id PK
            uuid shipment_id FK "Ref to SHIPMENTS (Logis)"
            string tracking_number UK "Resi: Unik"
            string status
            datetime created_at
        }
        TRACKING_HISTORIES {
            uuid id PK
            uuid tracking_id FK
            string location_name "Nama tempat/kota"
            float latitude "Koordinat Peta"
            float longitude "Koordinat Peta"
            string description
            datetime timestamp
        }
        TRACKINGS ||--o{ TRACKING_HISTORIES : "memiliki histori"
    }

    %% NOTIFICATION DB
    namespace notification_db {
        NOTIFICATION_LOGS {
            uuid id PK
            string recipient "Email/No HP"
            string event_type "tracking.ready, shipment.delayed"
            string status "SENT, FAILED"
            text message
            datetime sent_at
        }
    }
```

## 5. Microservices Architecture & Communication Flow

### 5.0. API Gateway Service (Pintu Masuk Utama)
- **Tugas Khusus**: Berperan sebagai *Reverse Proxy* dan mengatur *Routing* sentral. 
- **Alur Kerja**: Menerima request dari Frontend di Port Tunggal (Misal: `:8000`). Jika URL `/api/users/*`, arahkan ke *User Service*. Jika `/api/shipments/*`, arahkan ke *Shipment Service*.

### 5.1. User Management Service
- **Interfaces**: REST API & **gRPC Server**.
- **Kewajiban Baru**: Menyediakan `GET /health` (Ping Postgres DB).

### 5.2. Shipment Service
- **Interfaces**: REST API.
- **gRPC Client**: Memanggil `User` & `Fleet` service. Dilindungi oleh **Circuit Breaker**.
- **Message Publisher**: Mem-publish `shipment.created`.
- **Kewajiban Baru**: Menyediakan `GET /health` (Ping Postgres DB).

### 5.3. Fleet Management Service
- **Interfaces**: **gRPC Server** & RabbitMQ Consumer.
- **Kewajiban Baru**: Menyediakan `GET /health` (Ping Postgres DB).

### 5.4. Tracking Service
- **Interfaces**: REST API & RabbitMQ Consumer.
- **Kewajiban Baru**: Menyediakan `GET /health` (Ping Postgres DB).

### 5.5. Notification Service
- **Interfaces**: RabbitMQ Consumer.

## 6. Arsitektur Kode (*Pragmatic Clean Architecture*)
Mendukung ekosistem hibrida (REST, gRPC, RabbitMQ) dengan struktur yang sangat modular.
*(Terdapat folder `/proto` untuk gRPC, `/delivery/grpc` untuk RPC handler, dan `/pkg/breaker` untuk Circuit Breaker).*

## 7. Format Standar API Response (Custom Response)
Seluruh API Service dan API Gateway harus menyeragamkan respons JSON ke Frontend, mencegah kebocoran *stack trace* / SQL Error.

**Format Sukses (HTTP 200/201):**
```json
{
  "status": "success",
  "message": "Shipment berhasil dibuat",
  "data": { ... },
  "trace_id": "req-1234-abcd"
}
```

**Format Error (HTTP 4xx/5xx):**
```json
{
  "status": "error",
  "message": "Terjadi kesalahan internal pada server", 
  "error_code": "ERR_INTERNAL_SERVER", 
  "trace_id": "req-1234-abcd" 
}
```

## 8. Strategi Pengujian (*Testing Strategy*)
- **Unit Testing (`go test`)**: Menggunakan *Mocking* pada Layer Usecase.
- **Integration Testing**: Menggunakan *Testcontainers*.
- **End-to-End (E2E) Testing**: Menguji aliran data lintas-service berdasarkan penelusuran `Trace ID`.

## 9. Implementation Plan (Infrastructure)
Sistem akan dibungkus menggunakan `docker-compose.yml` untuk otomatisasi seluruh layanan inti dan *observability*. 
**Penting (Port Mapping):** Untuk menghindari bentrok (*conflict*) dengan layanan *database* yang mungkin sudah berjalan di mesin lokal pengembang, sistem ini akan menggunakan konfigurasi *port* dan nama *container* kustom:
- **API Gateway**: Terekspos untuk umum di port `8000` (Container: `logistic-gateway`)
- **PostgreSQL**: Terkspos internal di port `5433` (Container Name: `logistic-postgres`)
- **Redis**: Terekspos internal di port `6380` (Container Name: `logistic-redis`)
- **RabbitMQ**: Terekspos di port `5673` & UI di `15673` (Container Name: `logistic-rabbitmq`)
- **Grafana, Loki, Promtail**: Terekspos di port `3000` untuk UI Grafana (Stack Logging).
- *5 Service Go (Akan di-orchestrate bersamaan)*

## 10. Approval & Next Steps
> [!IMPORTANT]
> Dokumen PRD V1.7 kini merupakan Cetak Biru (Blueprint) Microservices Tingkat Lanjut yang Sempurna. Telah mencakup seluruh "12-Factor App principles" dan "Fault Tolerance/Resilience Patterns".
> 
> Mari berikan persetujuan akhir untuk memasuki tahap Eksekusi Kode Golang.