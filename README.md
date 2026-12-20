# MySQL to Parquet

Export the result of a MySQL query to a Parquet file.

## Install

With [Homebrew](https://brew.sh/):

```bash
brew install nicola-strappazzon/tap/mysql-parquet
xattr -d com.apple.quarantine /opt/homebrew/bin/mysql-parquet
```

The `xattr` line is only needed on macOS.

Or with the install script:

```bash
sudo bash < <(curl -fsSL https://raw.githubusercontent.com/nicola-strappazzon/mysql-parquet/main/install.sh)
```

## Usage

```bash
mysql-parquet --user=foo --password=1234 --database=shop --query="SELECT * FROM users" --parquet=users
```

This writes `users.parquet`. See all options with `mysql-parquet --help`.
