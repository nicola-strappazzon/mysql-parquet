# MySQL to Parquet

Export the result of a MySQL query to a Parquet file.

## Installation

### macOS

Using [Homebrew](https://brew.sh/):

```bash
brew install nicola-strappazzon/tap/mysql-parquet
```

The Homebrew cask automatically removes the macOS quarantine attribute from the
installed binary. No manual `xattr` command is needed. This applies only on macOS.

### Linux

```bash
curl -sL https://github.com/nicola-strappazzon/mysql-parquet/releases/latest/download/mysql-parquet_linux_amd64.tar.gz | tar -xz
sudo mv mysql-parquet /usr/local/bin/mysql-parquet
```

For ARM, replace `amd64` with `arm64`.

## Usage

```bash
mysql-parquet --user=foo --password=1234 --database=shop --query="SELECT * FROM users" --parquet=users
```

This writes `users.parquet`. See all options with `mysql-parquet --help`.
