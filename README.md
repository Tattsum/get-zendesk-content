# Zendesk コンテンツ PDF 変換ツール

## 概要

ZendeskのサポートページからコンテンツをダウンロードしPDF形式に変換するGoツールです。
変換されたPDFはNotebookLMに入力することを目的としています。

## 機能

### 主要機能

1. **Zendesk API認証**: API トークン認証でZendeskヘルプセンターにアクセス
2. **コンテンツ取得**:
   - 全記事の一括取得（カーソルベースページネーション対応）
   - セクション別記事取得
   - 単一記事取得
3. **PDF変換**: HTMLコンテンツをHeadless Chrome（go-rod）でPDF変換
4. **ファイル出力**: カテゴリ・セクション階層に基づく構造化ディレクトリ
5. **記事兼セクション対応**: 記事とセクションの両方の機能を持つエンティティでPDFとディレクトリを同時作成

### 技術仕様

- **言語**: Go 1.24
- **配布形式**: クロスプラットフォーム対応バイナリ
- **主要依存関係**:
  - `github.com/go-rod/rod`: PDF変換用Headless Chrome
  - 標準ライブラリ中心の軽量設計

## アーキテクチャ設計

### コンポーネント構成

```
main.go              # エントリーポイント
├── cmd/             # コマンドライン処理
├── internal/
│   ├── zendesk/     # Zendesk API クライアント
│   ├── pdf/         # PDF変換処理
│   ├── config/      # 設定管理
│   └── logger/      # ログ処理
└── pkg/
    └── models/      # データ構造定義
```

### データフロー

1. **設定読み込み** → Zendesk認証情報とオプション設定
2. **API呼び出し** → Zendeskからコンテンツ取得
3. **コンテンツ解析** → HTML/Markdownの前処理
4. **PDF変換** → 各記事をPDFファイルに変換
5. **ファイル出力** → 構造化ディレクトリに保存

## 使用予定のライブラリ

### 標準ライブラリ

- `net/http`: HTTP クライアント
- `encoding/json`: JSON 処理
- `flag`: コマンドライン引数
- `os`, `path/filepath`: ファイル操作

### 外部ライブラリ (候補)

- PDF変換: `github.com/go-rod/rod` (headless browser) または `github.com/SebastiaanKlippert/go-wkhtmltopdf`
- CLI: `github.com/spf13/cobra` (高機能なCLIが必要な場合)

## コマンドライン仕様

### インストール

#### バイナリダウンロード（推奨）

```bash
# 最新版をダウンロード（各プラットフォーム向け）
# macOS (Intel): zendesk-pdf-darwin-amd64
# macOS (Apple Silicon): zendesk-pdf-darwin-arm64
# Linux (x86_64): zendesk-pdf-linux-amd64
# Windows (x86_64): zendesk-pdf-windows-amd64.exe
```

#### ソースからビルド

```bash
git clone https://github.com/Tattsum/get-zendesk-content.git
cd get-zendesk-content
make build
```

### 基本使用法

#### 全記事を取得

```bash
./zendesk-pdf --domain=yourcompany --email=user@example.com --token=your_token

# または環境変数を使用
export ZENDESK_DOMAIN=yourcompany
export ZENDESK_EMAIL=user@example.com
export ZENDESK_TOKEN=your_token
./zendesk-pdf
```

#### 特定セクションのみ取得

```bash
./zendesk-pdf --domain=yourcompany --section-id=12345 --email=user@example.com --token=your_token
```

#### 単一記事を取得

```bash
./zendesk-pdf --domain=yourcompany --article-id=67890 --email=user@example.com --token=your_token
```

### コマンドライン引数

#### 必須引数

- `--domain`: Zendeskドメイン（例：yourcompany または support.yourcompany.com）
- `--email`: ユーザーメールアドレス
- `--token`: Zendesk API トークン

#### オプション引数

- `--output-dir`: 出力ディレクトリ（デフォルト: ./output）
- `--section-id`: 特定セクションIDを指定して取得
- `--article-id`: 特定記事IDを指定して取得
- `--parallel`: 並列処理数（デフォルト: 5）
- `--format`: 出力形式（現在はpdfのみ対応）
- `--verbose`: 詳細ログ出力を有効化
- `--help`: ヘルプ表示

#### 環境変数

```bash
export ZENDESK_DOMAIN=your_domain
export ZENDESK_EMAIL=your_email
export ZENDESK_TOKEN=your_token
```

## 出力ディレクトリ構造

```
output/
├── カテゴリ名1/
│   ├── セクション名1/
│   │   ├── 記事タイトル1.pdf
│   │   └── 記事タイトル2.pdf
│   └── セクション名2/
│       ├── 親セクション/
│       │   ├── 子セクション1/
│       │   │   └── 記事タイトル3.pdf
│       │   └── 子セクション2/
│       │       └── 記事タイトル4.pdf
│       └── 記事タイトル5.pdf
└── カテゴリ名2/
    └── ...
```

### 記事兼セクション機能

記事が「一覧」「ガイド」「マニュアル」などのキーワードを含む場合、またはセクション名と類似する場合、PDFファイルとディレクトリの両方が作成されます：

```
output/
└── カテゴリ名/
    └── セクション名/
        ├── 指標一覧 - Yappli Analytics.pdf     # 記事としてのPDF
        └── 指標一覧 - Yappli Analytics/         # セクションとしてのディレクトリ
```

## 開発・ビルド

### 開発環境

```bash
# 依存関係のインストール
make deps

# 開発時のクイックチェック
make dev

# フォーマットとリント
make fmt lint

# テスト実行
make test
```

### ビルド

```bash
# 現在のプラットフォーム向けビルド
make build

# 全プラットフォーム向けビルド
make build-all

# リリース用ビルド（全チェック + ビルド）
make release
```

### CI/CD

```bash
# CI パイプライン実行
make ci

# セキュリティチェック
make sec vuln
```

## API トークンの取得方法

1. Zendesk管理画面にアクセス
2. 「管理」→「API」セクションに移動
3. 「トークンアクセス」を有効化
4. 新しいAPIトークンを生成
5. 生成されたトークンを安全に保存

## トラブルシューティング

### よくある問題

#### TLS ハンドシェイクエラー

```
solution: ドメイン名が正しいことを確認してください
- 標準Zendesk: yourcompany
- カスタムドメイン: support.yourcompany.com（フルドメイン）
```

#### 記事が取得できない

```
solution: APIトークンとメールアドレスの権限を確認してください
- ヘルプセンターの記事にアクセス権限があること
- APIトークンが有効であること
```

#### PDF変換が失敗する

```
solution: システムにChromeブラウザがインストールされていることを確認してください
- macOS: Chromeが自動検出されます
- Linux: google-chrome または chromium-browser が必要
- Windows: Chrome.exe が PATH にあること
```

## ライセンス

MIT License - 詳細は LICENSE ファイルを参照してください。
