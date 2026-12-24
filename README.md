# FlowGrid

![FlowGrid Logo](https://github.com/user-attachments/assets/7a188c2b-9d31-43da-b881-e512192f4d70)

FlowGridは、シンプルで直感的なタスク管理アプリケーションです。プロジェクトベースのタスク管理、優先度設定、進捗トラッキング機能を提供します。

## 技術スタック

### フロントエンド
![Svelte](https://img.shields.io/badge/Svelte-5.63.0-blue)
![Vite](https://img.shields.io/badge/Vite-8.4.5-blue)
![Tailwind CSS](https://img.shields.io/badge/Tailwind%20CSS-4.3.5-blue)

### バックエンド
![Go](https://img.shields.io/badge/Go-1.27.5-blue)
![MySQL](https://img.shields.io/badge/MySQL-8.4-blue)

### インフラストラクチャ
![Docker Compose](https://img.shields.io/badge/Docker%20Compose-1.24-blue)

## クイックスタート

### 前提条件

- Node.js 24 と pnpm 10.34.10
- Go 1.27.5 以上
- Docker & Docker Compose
- Git

### ローカル開発環境のセットアップ

1. **リポジトリのクローン**
```bash
git clone https://github.com/sintaro-katuta/FlowGrid.git
cd FlowGrid
```

2. **ローカル環境の秘密情報を準備**

初回のみ、リポジトリ直下で次を実行します。既存の `.env` は上書きしません。

```bash
if [ ! -e .env ]; then
  (umask 077
   printf 'JWT_SECRET=%s\nMYSQL_PASSWORD=%s\nMYSQL_ROOT_PASSWORD=%s\n' \
     "$(openssl rand -hex 32)" "$(openssl rand -hex 32)" "$(openssl rand -hex 32)" > .env)
fi
```

既存環境では `.env.example` の3項目を確認してください。JWT の鍵は32バイト以上必要です。パスワードのハッシュと5分間のセッションはプロセス内に保持され、再起動すると失効します。

**MySQL 8.0 からの移行**　Compose は [MySQL 8.4.13.1](https://dev.mysql.com/doc/relnotes/mysql/8.4/en/news-8-4-13-1.html) を専用ボリューム `mysql_data_84` で起動します。初回は開発用の初期データが入ります。以前の `mysql_data` は自動変換されず、そこにあるデータは新環境に表示されません。

旧データが必要な場合は、起動前に旧環境のバックアップを作成し、[公式の移行手順](https://dev.mysql.com/doc/refman/8.4/en/upgrade-paths.html) に沿って隔離環境で復元と件数・権限の確認を済ませてください。テストデータと旧データを混在させないでください。旧ボリュームを新しいサーバーに直接マウントしたり、`docker compose down -v` で削除したりしないでください。初期化済みの 8.4 環境では `.env` だけを更新してもデータベースのパスワードは変わりません。

3. **バックエンドのセットアップ**（ローカル実行時はGo 1.27.5 以上）
```bash
cd backend
go mod download
```

4. **フロントエンドのセットアップ**（ローカル実行時はNode.js 24系）
```bash
cd ../front
corepack pnpm install --frozen-lockfile
cd ..
```

5. **Docker Composeでの起動**
```bash
# プロジェクトルートで実行
docker compose up -d --build
```

6. **アプリケーションへのアクセス**
- フロントエンド: http://localhost:3000
- バックエンドAPI: http://localhost:8080

フロントの `/auth` は入力形式だけを確認するデモです。ログインや登録の結果は Go API で確認してください。保護された API には `/login` が発行した Bearer トークンが必要です。`/logout` 後はそのトークンを再利用できません。

## プロジェクト構造

```
FlowGrid/
├── backend/          # Goバックエンド
│   ├── api/          # APIハンドラー
│   ├── models/       # データモデル
│   └── migrations/   # データベースマイグレーション
├── front/            # Svelteフロントエンド
│   ├── src/
│   │   ├── routes/   # ページルート
│   │   ├── lib/      # ユーティリティ
│   │   └── components/# UIコンポーネント
└── docs/             # ドキュメント
```

## 開発ガイド

### バックエンド開発
```bash
cd backend
go run main.go
```

### フロントエンド開発
```bash
cd front
pcorepack pnpm dev
```
