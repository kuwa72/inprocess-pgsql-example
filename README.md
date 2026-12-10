# inprocess-pgsql-example

このリポジトリは、Docker や GitHub Actions の service container を使わず、Go のテストから実物の PostgreSQL を起動して CI を実行する最小例です。

[![CI](https://github.com/kuwa72/inprocess-pgsql-example/actions/workflows/ci.yml/badge.svg)](https://github.com/kuwa72/inprocess-pgsql-example/actions/workflows/ci.yml)

## 仕組み

`embedded-postgres` は SQLite のような組み込みデータベースではありません。テストの開始時に PostgreSQL のバイナリを取得し、子プロセスとして起動します。テストプロセスは `pgx` で `127.0.0.1` 上の PostgreSQL に接続します。テストの終了時に PostgreSQL を停止し、使い捨てのデータ領域を削除します。

CI は次の順序で動きます。

1. `actions/setup-go` が Go 1.26 を用意する。
2. `go test -v ./...` がテストを開始する。
3. `embedded-postgres` が PostgreSQL 18.6.1 を取得して起動する。
4. テストが `CREATE TABLE`、`INSERT`、`SELECT` を実行する。
5. テストの後始末で PostgreSQL を停止する。

初回実行では PostgreSQL バイナリをダウンロードします。ローカルでは2回目以降、`os.UserCacheDir()/embedded-postgres/v2` にあるキャッシュを使います。Linux では通常 `~/.cache/embedded-postgres/v2` です。GitHub Actions の runner は実行ごとに破棄されるため、このワークフローでは毎回バイナリをダウンロードします。

## 通常の PostgreSQL サーバーとの違い

ここでは「実機」を、本番や staging で常駐する通常の PostgreSQL サーバーとします。

| 観点 | この例の embedded-postgres | 通常の PostgreSQL サーバー |
| --- | --- | --- |
| SQL エンジン | 実物の PostgreSQL。モックではない | 実物の PostgreSQL |
| 起動方法 | テストが子プロセスとして起動する | systemd、コンテナ、マネージドサービスなどが起動する |
| 生存期間 | テストごとに起動して停止する | 常駐する |
| データ | 既定では使い捨て。正常終了時に削除する | 永続化する |
| ポート | `Port(0)` で空いているポートを使う | 通常は固定ポートを使う |
| バージョン | ライブラリが固定した PostgreSQL 18.6.1 | 環境ごとに異なる |
| ロケールと encoding | `C` / `UTF8` | 環境ごとに異なる |
| 接続 | この例では `127.0.0.1` への TCP と `sslmode=disable` | TLS、Unix socket、専用ネットワークなどを使う場合がある |
| 認証 | テスト用のローカル認証 | 本番ではLDAP、IAM、クライアント証明書などを使う場合がある |
| 拡張機能 | PostGIS や pgvector は自動では入らない | 環境に合わせて導入できる |
| 性能 | CI ランナーのローカル disk と小さなデータ量で測る | 本番の disk、network、データ量、同時接続数で動く |
| 可用性 | 単一の使い捨てインスタンス | replication、backup、監視、 failover を持つ場合がある |
| 運用 | テスト終了時に削除する | backup、monitoring、patch 適用、容量管理が必要 |

## この CI でわかること

- Docker や service container がなくても、CI で実物の PostgreSQL を起動できる。
- アプリケーションと同じ PostgreSQL wire protocol を使ってテストできる。
- DDL、DML、Go の SQL driver が一緒に動くことを確認できる。

## この CI ではわからないこと

- 本番と同じ PostgreSQL バージョン、設定、拡張機能での互換性。
- 本番データ量での migration 時間や query 性能。
- TLS、 replication、 backup、 failover などの運用面。
- 多数の同時接続や高負荷時の挙動。

## 使い分け

embedded-postgres は、CI で高速に SQL の正しさを確認する用途に向いています。本番相当の確認まで置き換えるものではありません。本番が PostgreSQL 17 を使う場合は `postgres.DefaultConfig().Version(postgres.V17)` のようにメジャーバージョンを合わせます。拡張機能を使う場合は、その拡張機能を含む PostgreSQL 配布物を用意します。リリース前には、本番に近い staging 環境で migration と主要な query を確認します。

## ローカルで実行する

```sh
go test -v ./...
```

依存関係は Go 1.26 以降です。テストは `embedded-postgres` のキャッシュを使うため、2回目以降は初回より短く終わります。

## CI 設定

GitHub Actions の設定は [.github/workflows/ci.yml](.github/workflows/ci.yml) にあります。PostgreSQL 用の service container は定義していません。`go test -v ./...` だけで PostgreSQL の起動から SQL の実行までを確認します。
