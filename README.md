# Laravel DevContainer CLI

LaravelプロジェクトをDevContainer環境でセットアップするためのCLIツール。

## 特徴

- 🚀 インタラクティブなプロジェクト作成
- ⚙️ 柔軟な環境設定（PHP、Node.js、データベース）
- 🎨 フロントエンドスタック選択（Blade、Inertia + Vue/React、Livewire、API）
- 🛠️ 開発ツールの選択式インストール
- 📦 完全なDevContainer環境を自動生成

## インストール

```bash
go install github.com/linuxfirstMint/laravel-devcontainer-cli@latest
```

またはローカルでビルド：

```bash
git clone <このリポジトリ>
cd laravel-devcontainer-cli
go build -o laravel-devcontainer
```

## 使い方

### インタラクティブモード

```bash
laravel-devcontainer init
```

対話形式で以下を選択：
- プロジェクト名
- PHPバージョン (8.1, 8.2, 8.3, 8.4)
- Node.jsバージョン (18, 20, 22)
- データベース (MariaDB, MySQL, PostgreSQL)
- フロントエンドスタック
- 追加開発ツール

### 非インタラクティブモード

```bash
laravel-devcontainer init my-project \
  --php=8.3 \
  --node=22 \
  --db=postgres \
  --frontend=inertia-vue \
  --non-interactive
```

## フロントエンドスタック

- `blade` - Blade only (従来型)
- `inertia-vue` - Inertia.js + Vue 3
- `inertia-react` - Inertia.js + React
- `livewire` - Livewire
- `api` - API only

## 含まれる開発ツール

### 常にインストール
- Xdebug (デバッグ・カバレッジ)
- PHPStan/Larastan (静的解析)
- Laravel Pint (コードスタイル)
- Zsh + Oh My Zsh

### 選択式
- Pest (モダンなテストフレームワーク)
- Laravel Telescope (デバッグアシスタント)
- Laravel Debugbar (デバッグツールバー)
- Captain Hook (Git hooks)
- EditorConfig

## 生成されるファイル

```
my-project/
├── .devcontainer/
│   ├── .env              # 環境設定
│   ├── Dockerfile        # PHPコンテナ
│   ├── docker-compose.yml
│   ├── devcontainer.json
│   └── setup.sh          # セットアップスクリプト
├── .vscode/
│   ├── launch.json       # デバッグ設定
│   └── tasks.json        # タスク設定
├── .editorconfig         # (オプション)
└── README.md
```

## 使用例

### PHP 8.4 + PostgreSQL + React

```bash
laravel-devcontainer init my-spa \
  --php=8.4 \
  --node=22 \
  --db=postgres \
  --frontend=inertia-react
```

### API専用プロジェクト

```bash
laravel-devcontainer init my-api \
  --php=8.3 \
  --frontend=api \
  --non-interactive
```

## プロジェクト起動

```bash
cd my-project
code .
# VS Code: "Dev Containers: Reopen in Container"
# セットアップが完了したら:
php artisan serve --host=0.0.0.0
```

## ライセンス

MIT
