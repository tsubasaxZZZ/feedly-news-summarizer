# Feedly with OpenAI

このプロジェクトは、Feedlyからニュースフィードを収集し、OpenAIを使用してサマライズした後、データベースに格納し、ウェブインターフェースで表示するシステムです。

## 概要

このアプリケーションは以下の機能を提供します：

1. Feedly APIを使用して指定したストリームからニュースフィードを取得
2. 取得したニュースをMySQLデータベースに保存
3. OpenAI APIを使用してニュース記事をサマライズ
4. サマライズされたニュースをウェブインターフェースで表示

![](./images/screenshot1.jpg)

## システム構成

このプロジェクトは以下のコンポーネントで構成されています：

### バックエンド (Go)

- `cmd/getfeed`: Feedlyからニュースフィードを取得し、データベースに保存するコマンド
- `cmd/summarizefeed`: データベースに保存されたニュース記事をOpenAIでサマライズするコマンド
- `feedly.go`: Feedly APIとの連携機能
- `db.go`: データベース操作機能

### フロントエンド (Node.js)

- `web/app.js`: Express.jsを使用したウェブサーバー
- `web/views/`: EJSテンプレートを使用したビュー
- `web/public/`: 静的ファイル（CSS等）

### データベース

- MySQL 5.7を使用
- `db.sql`: データベーススキーマ定義

### デプロイメント

- `docker-compose.yml`: Dockerコンテナ設定
- `init-db.sh`: データベース初期化スクリプト

## セットアップ方法

### 前提条件

- Docker と Docker Compose
- Go 1.16以上
- Node.js 14以上
- Feedly Developer アカウント
- OpenAI API キー

### インストール手順

1. リポジトリをクローン

```bash
git clone https://github.com/tsubasaxZZZ/feedly-with-openai.git
cd feedly-with-openai
```

2. 環境変数を設定

```bash
cp env.sample .env
# .envファイルを編集して必要な環境変数を設定
```

3. Dockerコンテナを起動

```bash
docker-compose up -d
```

4. データベースの初期化

```bash
# docker-compose.ymlのinit-dbサービスが自動的にデータベースを初期化します
```

5. バックエンドのビルド

```bash
make build
```

6. フロントエンドの依存関係をインストール

```bash
cd web
npm install
```

## 使用方法

### フィードの取得

```bash
./getfeed -s [STREAM_ID] -c [COUNT]
```

オプション:
- `-s`: Feedly Stream ID (必須)
- `-c`: 取得するアイテム数 (デフォルト: 10)
- `-n`: 指定した時間以降のアイテムを取得 (Unix時間ミリ秒)
- `-f`: Feedlyからのみ取得し、DBに保存しない
- `-d`: DBへの接続のみをチェック

### フィードのサマライズ

```bash
./summarizefeed
```

オプション:
- `-d`: APIの結果のみをダンプし、DBに保存しない
- `-c`: 並行処理数 (デフォルト: 3)

### ウェブサーバーの起動

```bash
cd web
node app.js
```

ブラウザで http://localhost:3000 にアクセスすると、サマライズされたニュースが表示されます。

## 環境変数

### バックエンド

- `FEEDLY_REFRESH_TOKEN`: Feedly API リフレッシュトークン
- `STREAM_ID`: Feedly Stream ID
- `DB_HOST`: データベースホスト
- `DB_USER`: データベースユーザー
- `DB_PASSWORD`: データベースパスワード
- `AOAI_KEY`: Azure OpenAI API キー
- `AOAI_ENDPOINT`: Azure OpenAI エンドポイント

### フロントエンド

- `DB_HOST`: データベースホスト
- `DB_USER`: データベースユーザー
- `DB_PASSWORD`: データベースパスワード
- `DB_NAME`: データベース名 (通常は "feedly")

## 機能詳細

### ニュースフィード取得

Feedly APIを使用して指定したストリームからニュースフィードを取得します。取得したニュースはMySQLデータベースに保存されます。

### ニュースサマライズ

OpenAI APIを使用して、取得したニュース記事を日本語でサマライズします。サマライズ結果には以下の情報が含まれます：

- 記事の要約（400文字程度）
- 関連製品やサービス名
- 記事を読むのにかかる推定時間
- 想定読者（インフラ担当者、開発者、データサイエンティストなど）
- 記事の種類（技術記事、チュートリアル、アナウンスメントなど）

### ウェブインターフェース

Express.jsとEJSを使用したウェブアプリケーションで、サマライズされたニュースを表示します。以下の機能があります：

- 日付別、ソース別のニュース表示
- ページネーション
- キーワード検索
- ソース別フィルタリング
