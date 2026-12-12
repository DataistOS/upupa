```mermaid
flowchart LR
    UPUPA["upupa/"]

    UPUPA --> BACKEND["upupa_backend/ (Go)"]
    UPUPA --> DART["upupa_dart/ (Dart SDK)"]
    UPUPA --> FRONTEND["upupa_frontend/ (Flutter)"]
    UPUPA --> DOCS["upupa_docs/ (Sphinx)"]
    UPUPA --> OTHER["Root & Extra<br/>upupa_golang • upupa_javascript<br/>docker-compose.yaml • checks.sh"]

    BACKEND --> B_CMD["cmd/<br/>main.go • serve.go • static/"]
    BACKEND --> B_FEAT["internal/features/<br/>auth • backup • collections (fields, rules, indexes, batch, transfer)<br/>cron • hooks • mailer • migrations • profile • realtime • storage"]
    BACKEND --> B_STORE["internal/store/<br/>sqlite.go • repository.go • query.go • log_store.go • password_reset.go"]
    BACKEND --> B_PKG_ST["pkg/ (auth, models)<br/>storage/ (migrations, uploads, upupa_backend.db)"]

    DART --> D_LIB["lib/src/<br/>client.dart • auth_store.dart • exceptions.dart<br/>models/ (collection, field, record, rule)<br/>services/ (auth, base, collection, realtime, record, storage)"]
    DART --> D_TEST["test/<br/>client • models • services • v077_alignment"]

    FRONTEND --> F_LIB["lib/features/<br/>auth (models, pages, services, widgets)<br/>collections (models, pages, services, widgets/fields)<br/>settings (pages, services: backup, transfer)"]
    FRONTEND --> F_WEB_TEST["web/ • test/"]

    DOCS --> DOC_SRC["source/ (conf.py, index.rst, dart-sdk.rst)<br/>docs/architecture/ (01..04.md)<br/>Makefile • build/"]
```