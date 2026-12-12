```mermaid
flowchart TB
    subgraph CLIENT_LAYER["Client Layer"]
        UI["upupa_frontend (Flutter UI)<br/>auth • collections • settings"]
        SDK["upupa_dart SDK<br/>client • auth_store • services"]
    end

    subgraph SERVER_LAYER["upupa_backend (Go)"]
        ENTRY["cmd/main.go & serve.go<br/>+ cmd/static (Web build)"]
        AUTH["features/auth<br/>login • otp • mfa • oauth • reset • impersonate"]
        COLL["features/collections & hooks<br/>fields • rules • indexes • batch • transfer"]
        RT["features/realtime (hub.go)"]
        STOR["features/storage & media_sync.go"]
        OPS["features/migrations • cron • mailer • backup"]
        STORE["internal/store & pkg/models<br/>sqlite.go • repository.go • query.go • log_store.go"]
    end

    subgraph PERSIST_EXT["Storage & External Ecosystem"]
        DB["storage/upupa_backend.db<br/>+ storage/migrations"]
        TMP["storage/uploads (tmp_...)"]
        HM["HuMaNager Daemon<br/>biological_system/..."]
        BON["Bon Event Bus"]
    end

    UI --> SDK
    SDK -->|"REST / Auth / CRUD / Batch"| ENTRY
    SDK <-->|"Realtime Events"| RT

    ENTRY --> AUTH
    ENTRY --> COLL
    ENTRY --> STOR
    ENTRY --> OPS

    AUTH --> STORE
    COLL --> STORE
    COLL --> RT
    OPS --> STORE
    STORE <--> DB

    SDK -->|"File / Record Sync"| STOR
    STOR -->|"Stage tmp_..."| TMP
    STOR <-->|"Route & Save File / relative_path"| HM
    STOR -->|"Publish Event Payload"| BON
```