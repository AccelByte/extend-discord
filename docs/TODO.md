# TODO

- [ ] Replace party metadata cache from CloudSave game record to a proper DB-backed store.
  - Reason: current single-record CloudSave cache uses client-side optimistic retry/version guard and may still lose updates under high contention.
  - Scope: add durable schema, server-side concurrency control (transaction/CAS), and migrate read/write paths from `pkg/partycache`.
