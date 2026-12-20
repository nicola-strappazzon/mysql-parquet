#!/bin/bash

set -e

if [[ "${OSTYPE}" == "linux"* ]]; then
  OS="linux"
elif [[ "${OSTYPE}" == "darwin"* ]]; then
  OS="darwin"
else
  echo "Only works on Linux or Darwin."
  exit 1
fi

case "$(uname -m)" in
  x86_64 | amd64) ARCH="amd64" ;;
  arm64 | aarch64) ARCH="arm64" ;;
  *)
    echo "Only works on amd64 or arm64."
    exit 1
    ;;
esac

FILE="mysql-parquet_${OS}_${ARCH}.tar.gz"

if [[ $EUID -ne 0 ]]; then
  echo "The script install.sh is not running as root. Try using sudo."
  exit 2
fi

if ! type "wget" &> /dev/null; then
  echo "The program 'wget' is currently not installed, please install it to continue."
  exit
fi

TAG=$(wget -qO- "https://api.github.com/repos/nicola-strappazzon/mysql-parquet/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')

# Remove the binary installed by older releases under its previous name.
rm -f /usr/local/bin/mysql2parquet
if [ -L /usr/bin/mysql2parquet ]; then
  rm -f /usr/bin/mysql2parquet
fi

if [ -f /usr/local/bin/mysql-parquet ]; then
  rm -f /usr/local/bin/mysql-parquet
fi

if [ -L /usr/bin/mysql-parquet ]; then
  rm -f /usr/bin/mysql-parquet
fi

if [ -n "${FILE}" ]; then
  wget -qO- "https://github.com/nicola-strappazzon/mysql-parquet/releases/download/${TAG}/${FILE}" | tar xz -C /usr/local/bin/
fi

if [[ "${OSTYPE}" == "linux"* ]]; then
  if [ -f /usr/local/bin/mysql-parquet ]; then
    ln -s /usr/local/bin/mysql-parquet /usr/bin/mysql-parquet
  fi
fi
