# MySQL to Parquet

[![Test](https://github.com/nicola-strappazzon/mysql-parquet/actions/workflows/test.yaml/badge.svg?branch=main)](https://github.com/nicola-strappazzon/mysql-parquet/actions/workflows/test.yaml)
[![Latest Release](https://img.shields.io/github/release/nicola-strappazzon/mysql-parquet)](https://github.com/nicola-strappazzon/mysql-parquet/releases)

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

## Release validation

The [Release Check workflow](.github/workflows/release-check.yml) validates the
GoReleaser configuration, builds a snapshot, and installs its generated cask in a
temporary Homebrew prefix on macOS. It checks that quarantine is removed and the
CLI starts successfully, without publishing a release or changing existing
Homebrew installations.
