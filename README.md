# MySQL to Parquet

`mysql2parquet` is an easy exporter tool from a MySQL query result to a Parquet file.

## Install

It runs on Linux and macOS, on amd64 and arm64. Paste this at a terminal prompt:

```bash
sudo bash < <(curl -fsSL https://raw.githubusercontent.com/nicola-strappazzon/mysql-parquet/main/install.sh)
```

Or download the archive for your platform from the [releases page](https://github.com/nicola-strappazzon/mysql-parquet/releases).

## Usage

```bash
mysql2parquet --user=foo --password=1234 --database=shop \
  --query="SELECT * FROM users" --parquet=users
```

This writes `users.parquet`. See every option with:

```bash
mysql2parquet --help
```

### Type mapping

| MySQL                                                       | Parquet                        |
| ----------------------------------------------------------- | ------------------------------ |
| `TINYINT`, `SMALLINT`, `MEDIUMINT`, `INT`, `YEAR` and their unsigned `TINYINT`/`SMALLINT`/`MEDIUMINT` | `INT32` |
| `BIGINT`, `INT UNSIGNED`                                    | `INT64`                        |
| `BIGINT UNSIGNED`                                           | `INT64` annotated as `UINT_64` |
| `FLOAT`                                                     | `FLOAT`                        |
| `DOUBLE`, `DECIMAL`                                         | `DOUBLE`                       |
| anything else (dates, strings, JSON, ...)                   | `BYTE_ARRAY` (`UTF8`)          |

Nullable columns are written as optional fields, and SQL `NULL` values are written as Parquet nulls.
`DECIMAL` values are converted to `DOUBLE`, so values with more than about 15 significant digits lose precision.

## Development

Tasks use [Task](https://taskfile.dev):

```bash
task build   # build ./mysql2parquet
task tests   # run the tests
```

## Release

Every push runs the tests in GitHub Actions. To publish a release, tag a commit on `main` and push the tag:

```bash
git tag v1.1.0
git push origin v1.1.0
```

The `release` workflow runs [GoReleaser](https://goreleaser.com), which builds the binaries and publishes them in a GitHub release.
