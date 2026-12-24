# 開発ルール

1. `docs/spec.md` にない機能は作らず、先に確認する。
2. 作業（T1など）ごとにテストを通してからコミットする。コミットとpushは、開発者がローカルで動作を確認した後に行う。
3. APIキー、`.env`、実在する個人の情報、応募先の企業名をコミットしない。
4. 設計上の選択と理由は `docs/decisions.md` に残す。
5. 画面の文言、コメント、文書は日本語で書く。
6. SQLには必ず `tenant_id` の条件を付ける。

## コマンド

```bash
docker compose up --build -d --wait   # 起動
cd backend && go vet ./... && go test ./...
# DBを使うテスト（起動中のDBに専用テナントで接続し、終了時に削除する）
cd backend && TEST_DB_ADDR=127.0.0.1:13306 DB_PASSWORD=tsunagu_local go test ./internal/store
cd frontend && npm run build          # 型検査とビルド
```
