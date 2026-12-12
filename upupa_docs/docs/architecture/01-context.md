```mermaid
flowchart TB
    subgraph ECO["Dataist Ecosystem Context"]
        direction LR
        CLIENTS["Clients & Tools<br/>Daftarche • IranShahr • Apps"]
        SSOT["SSOT & Rules"]
        BON["Bon Event Bus"]
        HUMANAGER["HuMaNager Daemon<br/>biological_system/..."]
        DATAVORE["Datavore<br/>ERP & Archives"]
    end

    subgraph REPO["Upupa Repository (Monorepo)"]
        direction TB
        ROOT["Root Runtime & Ops<br/>docker-compose.yaml • Dockerfile<br/>checks.sh • storage • VERSION"]
        BACKEND["upupa_backend (Go)<br/>BaaS Core • Auth • Collections<br/>Realtime • Storage • Store • Cron"]
        DART["upupa_dart (Dart SDK)<br/>Client • AuthStore • Models<br/>Auth • Collection • Record<br/>Realtime • Storage Services"]
        FRONTEND["upupa_frontend (Flutter)<br/>Admin & App UI<br/>Auth • Collections • Settings"]
        DOCS["upupa_docs (Sphinx)<br/>source • Makefile • build<br/>docs/architecture"]
        EXTRA["Complementary Dirs<br/>upupa_golang • upupa_javascript"]
    end

    CLIENTS --> DART
    CLIENTS --> FRONTEND
    SSOT -.-> BACKEND
    DART <--> BACKEND
    FRONTEND <--> BACKEND
    BACKEND <--> BON
    BACKEND <--> HUMANAGER
    BON --> DATAVORE
    ROOT --> BACKEND
    DOCS -.-> REPO
    EXTRA -.-> REPO
```