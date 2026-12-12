```mermaid
%%{init: {
  "theme": "base",
  "flowchart": {
    "curve": "stepAfter",
    "padding": 14,
    "nodeSpacing": 20,
    "rankSpacing": 32
  },
  "themeVariables": {
    "fontFamily": "'Vazirmatn', 'Tahoma', 'Arial', sans-serif",
    "fontSize": "13px",
    "primaryColor": "#1e293b",
    "primaryTextColor": "#f8fafc",
    "primaryBorderColor": "#64748b",
    "lineColor": "#94a3b8",
    "clusterBkg": "#0f172a",
    "clusterBorder": "#334155",
    "edgeLabelBackground": "#0f172a"
  }
}}%%
flowchart TB
    subgraph AUTH_ST["Auth & Session States"]
        direction TB
        A0["Unauthenticated"] -->|"Login / OTP / MFA / OAuth / Reset"| A1["Challenge / Pending"]
        A1 -->|"Verified Token"| A2["Authenticated (auth_store)"]
        A2 -->|"Impersonate"| A3["Impersonated Session"]
        A3 -->|"Exit Impersonation"| A2
        A2 -->|"Logout / Expired"| A0
    end

    subgraph DATA_ST["Schema & Record Lifecycle"]
        direction TB
        D0["Schema / Rules Defined"] -->|"Validate Fields & Rules"| D1["Record / Batch Pending"]
        D1 -->|"Persist in Store"| D2["Persisted"]
        D2 -->|"Broadcast via hub.go"| D3["Realtime Synced"]
        D2 -->|"Export / Import / Backup"| D4["Transferred / Backed Up"]
    end

    subgraph FILE_ST["Media & Sync Lifecycle"]
        direction TB
        M0["Client File Selected"] -->|"Stage tmp_... in storage/uploads"| M1["Staged Temp File"]
        M1 -->|"Send to HuMaNager"| M2["Routed to biological_system"]
        M2 -->|"Save relative_path & Remove Temp"| M3["Linked & Clean"]
        M1 -.->|"Error"| M4["Failed / Cleanup Temp"]
    end

    subgraph SYS_ST["Runtime & Background States"]
        direction TB
        S0["Boot (cmd/serve.go)"] -->|"migrations/runner.go"| S1["DB Ready"]
        S1 -->|"cron/scheduler.go"| S2["Scheduled Jobs & Logs"]
        S1 -->|"realtime_service"| S3["Connected / Reconnecting / Disconnected"]
    end

    AUTH_ST --> DATA_ST --> FILE_ST --> SYS_ST
```