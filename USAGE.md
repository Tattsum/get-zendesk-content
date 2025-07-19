# 使用方法

## 前提条件

- ZendeskのAPIトークンが必要です
- Chromeまたは Chromium がシステムにインストールされている必要があります（PDF変換に使用）

## APIトークンの取得方法

1. Zendeskの管理センターにログイン
2. 「アプリと統合」> 「API」> 「Zendesk API」に移動
3. 新しいAPIトークンを作成
4. トークンを安全に保存

## 基本的な使用例

### 1. 全ての記事をPDF化

```bash
./bin/zendesk-pdf \
  --domain=yourcompany \
  --email=admin@yourcompany.com \
  --token=your_api_token_here \
  --verbose
```

### 2. 特定のセクションのみPDF化

```bash
./bin/zendesk-pdf \
  --domain=yourcompany \
  --email=admin@yourcompany.com \
  --token=your_api_token_here \
  --section-id=123456789 \
  --output-dir=./my_pdfs
```

### 3. 単一記事のPDF化

```bash
./bin/zendesk-pdf \
  --domain=yourcompany \
  --email=admin@yourcompany.com \
  --token=your_api_token_here \
  --article-id=987654321
```

### 4. 環境変数を使用

```bash
export ZENDESK_DOMAIN=yourcompany
export ZENDESK_EMAIL=admin@yourcompany.com
export ZENDESK_TOKEN=your_api_token_here

./bin/zendesk-pdf --verbose
```

## 出力結果

PDFファイルは以下の構造で保存されます：

```
output/
├── カテゴリ名1/
│   ├── セクション名1/
│   │   ├── 記事タイトル1.pdf
│   │   └── 記事タイトル2.pdf
│   └── セクション名2/
│       └── 記事タイトル3.pdf
└── カテゴリ名2/
    └── ...
```

## NotebookLMでの利用

1. 生成されたPDFファイルをNotebookLMにアップロード
2. 複数のPDFを一度にアップロードしてナレッジベースを構築
3. Zendesk記事の内容に基づいてAIとの対話が可能

## トラブルシューティング

### API認証エラー

- ドメイン名が正しいか確認（.zendesk.com は不要）
- メールアドレスとAPIトークンが正しいか確認
- APIトークンが有効かZendeskの管理画面で確認

### PDF生成エラー

- Chromeがインストールされているか確認
- 十分なディスク容量があるか確認
- 権限エラーの場合は出力ディレクトリの書き込み権限を確認

### 大量データの処理

- `--parallel` オプションで並列数を調整（デフォルト: 5）
- APIレート制限に注意（自動的に待機時間を挿入）
