# yuyake-point

夕焼けマルシェ向けポイントカードAPI。

## アーキテクチャ

機能単位モジュール(`internal/pointcard`)+ 内部レイヤー分割。依存方向は一方向。

```
handler → usecase → domain/repository (interface) ← infra (実装)
                        ↓
                     domain
```

- `domain`: エンティティ・値オブジェクト・業務ルール(ステータス算出など)。他レイヤーに依存しない。
- `domain/repository`: usecaseが要求する永続化操作のinterface(SQLは書かない)。
- `usecase`: ユースケースの手順制御。`domain/repository`のinterfaceにのみ依存し、`infra`はimportしない。
- `infra`: `domain/repository`のinterfaceをPostgreSQL(`database/sql` + `github.com/lib/pq`)で実装。
- `handler`: HTTPリクエストの受け取り・DTO変換・usecase呼び出し・エラーのHTTPステータス変換のみを行う。SQLや業務ルールは書かない。
- `shared/config`: 環境変数からの設定読み込み。
- `shared/db`: `*sql.DB`の生成。
- `shared/httperror`: domain/usecaseエラー → HTTPステータスの変換。
- `cmd/api/main.go`: DB接続・infra/usecase/handlerの生成・routerへの登録・サーバー起動のみを行う(DI合成ルート)。ビジネスロジックやSQLは持たない。

## セットアップ(ローカルでPostgreSQLを起動して動かす)

### 0. 環境変数ファイルを用意

```bash
cp .env.example .env
```

`.env` の内容(`docker-compose.yml` のPostgreSQL設定と `cmd/api` のDB接続設定を兼ねる):

```
POSTGRES_DB=yuyake_point
POSTGRES_USER=yuyake
POSTGRES_PASSWORD=yuyake
POSTGRES_PORT=5432

DATABASE_URL=postgres://yuyake:yuyake@localhost:5432/yuyake_point?sslmode=disable
ADDR=:8080
```

### 1. PostgreSQLをdocker-composeで起動

```bash
make up
# 内部で: docker compose up -d
```

起動確認:

```bash
docker compose ps
```

### 2. migrationを適用

`migrations/0001_init.sql` を `psql` で流します(`.env` の `DATABASE_URL` を使用)。

```bash
make migrate
# 内部で: psql "$DATABASE_URL" -f migrations/0001_init.sql
```

ホストに`psql`が無い場合は、コンテナ内の`psql`を使う代替コマンド:

```bash
docker compose exec -T postgres \
  psql -U yuyake -d yuyake_point < migrations/0001_init.sql
```

### 3. APIサーバーを起動

```bash
make run
# 内部で: go run ./cmd/api
```

`.env` を読み込まずに直接環境変数を渡す場合:

```bash
export DATABASE_URL="postgres://yuyake:yuyake@localhost:5432/yuyake_point?sslmode=disable"
export ADDR=":8080"
go run ./cmd/api
```

### 4. 停止

```bash
make down
# 内部で: docker compose down
```

## テスト

```bash
make check   # go build ./... && go vet ./... && go test ./...
```

個別に実行する場合:

```bash
go build ./...
go vet ./...
go test ./...
```

## API動作確認(curl)

サーバー起動後(`make run`)、別ターミナルで実行します。

```bash
# 1. 来場者登録
curl -s -X POST localhost:8080/visitors \
  -H "Content-Type: application/json" \
  -d '{"name": "吉田"}'
# => {"id":1,"name":"吉田"}

# 2. イベント登録
curl -s -X POST localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{"name": "夕焼けマルシェ 第1回", "event_date": "2026-07-08"}'
# => {"id":1,"name":"夕焼けマルシェ 第1回","event_date":"2026-07-08"}

# 3. スタンプ付与
curl -s -X POST localhost:8080/stamps \
  -H "Content-Type: application/json" \
  -d '{"visitor_id": 1, "event_id": 1}'
# => {"id":1,"visitor_id":1,"event_id":1,"stamped_at":"..."}

# 4. ポイントカード取得
curl -s localhost:8080/visitors/1/point-card
# => {"visitor_id":1,"stamp_count":1,"status":"beginner"}

# 5. 同じ visitor_id / event_id で再度スタンプ → 409 Conflict になることを確認
curl -i -s -X POST localhost:8080/stamps \
  -H "Content-Type: application/json" \
  -d '{"visitor_id": 1, "event_id": 1}'
# => HTTP/1.1 409 Conflict
# => {"error":"stamp already exists for this visitor and event"}

# (参考) 存在しない来場者 → 404
curl -i -s localhost:8080/visitors/999/point-card

# (参考) 不正なJSON → 400
curl -i -s -X POST localhost:8080/visitors -d '{'
```
