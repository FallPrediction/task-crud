# Task CRUD API

以 Go、Gin、Bun 和 PostgreSQL 實作的 Task CRUD API。

## 需求

- Go 1.27.4 或相容版本
- Docker Compose
- [golang-migrate](https://github.com/golang-migrate/migrate)

## 啟動專案

1. 複製環境變數範例：

   ```bash
   cp .env.example .env
   ```

2. 編輯 `.env`，至少設定資料庫帳號和密碼：

   ```dotenv
   DB_USERNAME=postgres
   DB_PASSWORD=your-password
   ```

   使用 Docker Compose 啟動時，`DB_HOST` 應維持為 `postgres`。如果要從主機執行 migration，請將 migration 使用的連線位址改為 `localhost`，因為 PostgreSQL 已映射到主機的 `5432` port。

3. 啟動 PostgreSQL 和 API：

   ```bash
   docker compose up -d --build
   ```

API 啟動後可透過 `http://localhost:8080` 存取。


## DB migration
### 安裝 golang-migrate

請依照官方文件安裝 `golang-migrate`：

[golang-migrate Installation](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate)

### Migrate
使用與 `.env` 相同的資料庫帳號、密碼和資料庫名稱執行 migration。以下範例假設已安裝 `migrate`，且 PostgreSQL 從主機以 `localhost:5432` 存取：

```bash
export POSTGRESQL_URL='postgres://<使用者名稱>:<密碼>@localhost:5432/<資料庫名稱>?sslmode=disable'
migrate -database "$POSTGRESQL_URL" -path db/migrations up
```

或直接使用環境變數組合連線字串：

```bash
export POSTGRESQL_URL="${DB_DRIVER}://${DB_USERNAME}:${DB_PASSWORD}@localhost:${DB_PORT}/${DB_DATABASE}?sslmode=disable"
migrate -database "$POSTGRESQL_URL" -path db/migrations up
```

## API 範例
建立任務

```bash
curl -X POST http://localhost:8080/tasks \
  -H 'Content-Type: application/json' \
  -d '{"name":"task 1","status":0}'
```

## 測試

在專案根目錄執行：

```bash
go test ./...
```
