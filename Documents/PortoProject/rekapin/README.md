# Rekapin.ai

Cukup kirim struk lewat chat. Laporan rapi otomatis.

## Overview
Rekapin.ai adalah boilerplate backend untuk pembukuan berbasis chat. Fokus utama: webhook chat, OCR async, confidence score, duplikasi, approval, dan pelaporan ringan.

## Architecture (high level)
- Chat webhook -> parser -> transaksi (draft/confirmed) -> audit log
- Receipt upload -> draft transaksi + job OCR -> hasil OCR -> confidence + approval
- Reporting API -> agregasi transaksi (income/expense)

## Directory structure
- cmd/api: HTTP server (webhooks + API)
- cmd/worker: worker async (OCR pipeline)
- internal/httpserver: routing + handlers
- internal/services: business logic (chat, transaction, approval, report)
- internal/parse: parser chat command
- internal/repository: interface + memory implementation
- internal/queue: interface + in-memory queue
- migrations: schema SQL

## Local development
1) Copy env
   - cp .env.example .env
2) Optional: run Postgres/Redis
   - docker-compose up -d
3) Run API
   - make run-api
4) Run worker (optional if INLINE_WORKER=true)
   - make run-worker

## Example webhook payload
POST /webhooks/telegram
{
  "workspace_id": "ws_1",
  "user_id": "user_1",
  "message": "catat beli galon 19k operasional",
  "receipt_url": ""
}

POST /webhooks/telegram (receipt)
{
  "workspace_id": "ws_1",
  "user_id": "user_1",
  "message": "",
  "receipt_url": "https://files.example/receipt.jpg"
}

## Notes
- Repo/queue masih in-memory. Ganti dengan Postgres/Redis untuk produksi.
- Approval threshold memakai APPROVAL_THRESHOLD.
- OCR masih mock; ganti MockOCRService dengan integrasi OCR.

## Next steps you can add
- Implementasi repository Postgres + migrations runner
- Integrasi queue (Redis/Asynq/SQS)
- OCR service real + confidence calibration
- Duplicate detection via similarity hash
- Auth + role-based access
