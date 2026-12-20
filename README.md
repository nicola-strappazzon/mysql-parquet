# MySQL to Parquet

Export the result of a MySQL query to a Parquet file.

## Install

```bash
sudo bash < <(curl -fsSL https://raw.githubusercontent.com/nicola-strappazzon/mysql-parquet/main/install.sh)
```

## Usage

```bash
mysql-parquet --user=foo --password=1234 --database=shop --query="SELECT * FROM users" --parquet=users
```

This writes `users.parquet`. See all options with `mysql-parquet --help`.
