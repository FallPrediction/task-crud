# Task CRUD API

以 Go、Gin、Bun 和 SQLite in-memory 實作的 Task CRUD API。

## 使用 Docker 啟動
SQLite 使用 in-memory database，不需要設定資料庫連線相關環境變數。

建立 image：

```bash
docker build -t task-crud .
```

啟動 container：

```bash
docker run -e GIN_MODE=release -p 8080:8080 task-crud
```

API 預設執行於 `http://localhost:8080`。資料只會存在目前的 container 執行期間，container 停止或重啟後會清除。

## 本機啟動

```bash
go run main.go
```

## API

| Method | Path | 說明 |
| --- | --- | --- |
| `GET` | `/tasks` | 取得任務列表 |
| `POST` | `/tasks` | 建立任務 |
| `PUT` | `/tasks/:id` | 更新任務 |
| `DELETE` | `/tasks/:id` | 刪除任務 |

建立任務範例：

```bash
curl -X POST http://localhost:8080/tasks \
  -H 'Content-Type: application/json' \
  -d '{"name":"task 1","status":0}'
```

## 測試

```bash
go test ./...
```
