# MySQL to Parquet

`mysql2parquet` runs a query against MySQL and saves the result as a Parquet file.

## Install

Linux and macOS, amd64 and arm64:

```bash
sudo bash < <(curl -fsSL https://raw.githubusercontent.com/nicola-strappazzon/mysql-parquet/main/install.sh)
```

Or download it from the [releases page](https://github.com/nicola-strappazzon/mysql-parquet/releases/latest).

## Usage

```bash
mysql2parquet --user=foo --password=1234 --database=shop \
  --query="SELECT * FROM users" --parquet=users
```

This writes `users.parquet`.

| Option       | Default     | Description                                     |
| ------------ | ----------- | ----------------------------------------------- |
| `--host`     | `127.0.0.1` | MySQL host.                                     |
| `--port`     | `3306`      | MySQL port.                                     |
| `--user`     | `root`      | MySQL user.                                     |
| `--password` |             | MySQL password. Required.                       |
| `--database` |             | Database to use. Required.                      |
| `--query`    |             | SQL to run. Required.                           |
| `--parquet`  |             | Output file name, without extension. Required.  |

For large extractions you can set session variables before the query:

```bash
--query="SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED; SELECT * FROM users"
```

## Types

| MySQL                                   | Parquet                 |
| --------------------------------------- | ----------------------- |
| `TINYINT`, `SMALLINT`, `MEDIUMINT`, `INT`, `YEAR` | `INT32`       |
| `BIGINT`, `INT UNSIGNED`                | `INT64`                 |
| `BIGINT UNSIGNED`                       | `INT64` (`UINT_64`)     |
| `FLOAT`                                 | `FLOAT`                 |
| `DOUBLE`, `DECIMAL`                     | `DOUBLE`                |
| Everything else                         | `BYTE_ARRAY` (`UTF8`)   |

`NULL` values are kept as nulls. `DECIMAL` becomes `DOUBLE`, so very long decimals lose precision.

## Development

```bash
task build
task tests
```

To release, push a tag like `v1.1.0`. GoReleaser builds and publishes the binaries.
