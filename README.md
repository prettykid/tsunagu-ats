# Tsunagu ATS

過去の応募者データで求人要件を見直す、採用管理システムのPoCです。開発中です。

## 起動

Docker Desktopが必要です。

```bash
docker compose up --build -d --wait
```

http://localhost:3000 を開きます。初回起動時に架空のサンプルデータを登録します。

停止は `docker compose down`、データも削除する場合は `docker compose down -v` です。

## 文書

- [仕様書](docs/spec.md)
- [設計の記録](docs/decisions.md)
