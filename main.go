package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/xitongsys/parquet-go-source/local"
	"github.com/xitongsys/parquet-go/writer"

	_ "github.com/go-sql-driver/mysql"
)

type config struct {
	User     string
	Host     string
	Port     int
	Password string
	Database string
	Query    string
	Parquet  string
}

type column struct {
	Name     string
	Type     string
	Nullable bool
}

type Tag struct {
	Tag string
}

type Header struct {
	Tag    string
	Fields []Tag
}

// USAGE is a const to have help description for CLI.
const USAGE = `mysql2parquet %s.
Usage:
	mysql2parquet [--help | --version ]
	mysql2parquet --user=foo --password=1234 --database=foo --query="SELECT * FROM users" --parquet=users.parquet
Options:
  --help       Show this help.
  --version    Print version numbers.
  --user       User for login if not current user.
  --host       Connect to host.
  --port       Port number to use for connection.
  --password   Password to use when connecting to server.
  --database   Database to use.
  --query      Execute SQL and quit.
  --parquet    File name to save SQL result in parquet format, without extension.
Tips:
  Try to use any of session variables to perform the extraction, before query:
    SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED;
    SET SQL_BIG_SELECTS=1;
    SET SQL_BUFFER_RESULT=1;
  Example:
    SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED; SELECT * FROM users;
`

// VERSION is set at build time by GoReleaser.
var VERSION = "dev"

func help(rc int) {
	fmt.Printf(USAGE, VERSION)
	os.Exit(rc)
}

func main() {
	fHelp := flag.Bool("help", false, "")
	fVersion := flag.Bool("version", false, "")
	fUser := flag.String("user", "root", "")
	fHost := flag.String("host", "127.0.0.1", "")
	fPort := flag.Int("port", 3306, "")
	fPassword := flag.String("password", "", "")
	fDatabase := flag.String("database", "", "")
	fQuery := flag.String("query", "", "")
	fParquet := flag.String("parquet", "", "")

	flag.Usage = func() { help(1) }
	flag.Parse()

	switch {
	case *fVersion:
		fmt.Println(VERSION)
		os.Exit(0)
	case *fHelp:
		help(0)
	case len(*fPassword) == 0:
		help(1)
	case len(*fDatabase) == 0:
		help(1)
	case len(*fQuery) == 0:
		help(1)
	case len(*fParquet) == 0:
		help(1)
	}

	cfg := config{
		User:     *fUser,
		Host:     *fHost,
		Port:     *fPort,
		Password: *fPassword,
		Database: *fDatabase,
		Query:    *fQuery,
		Parquet:  *fParquet,
	}

	if err := run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "mysql2parquet: %s\n", err)
		os.Exit(1)
	}
}

func dsn(cfg config) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8&multiStatements=true",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
	)
}

// fieldTag builds the parquet-go tag for a column, keys in a fixed order.
func fieldTag(c column) string {
	tag := []string{"name=" + c.Name}

	switch c.Type {
	case "TINYINT", "SMALLINT", "MEDIUMINT", "INT", "YEAR",
		"UNSIGNED TINYINT", "UNSIGNED SMALLINT", "UNSIGNED MEDIUMINT":
		tag = append(tag, "type=INT32")
	case "BIGINT", "UNSIGNED INT":
		tag = append(tag, "type=INT64")
	case "UNSIGNED BIGINT":
		tag = append(tag, "type=INT64", "convertedtype=UINT_64")
	case "FLOAT":
		tag = append(tag, "type=FLOAT")
	case "DECIMAL", "DOUBLE":
		tag = append(tag, "type=DOUBLE")
	case "DATE", "DATETIME", "TIMESTAMP", "CHAR", "VARCHAR", "TEXT":
		tag = append(tag, "type=BYTE_ARRAY", "convertedtype=UTF8")
	default:
		tag = append(tag, "type=BYTE_ARRAY", "convertedtype=UTF8", "encoding=PLAIN_DICTIONARY")
	}

	if c.Nullable {
		tag = append(tag, "repetitiontype=OPTIONAL")
	}

	return strings.Join(tag, ",")
}

// schema builds the JSON schema used by the parquet JSON writer.
func schema(name string, columns []column) (string, error) {
	h := Header{Tag: "name=" + name}
	for _, c := range columns {
		h.Fields = append(h.Fields, Tag{fieldTag(c)})
	}

	md, err := json.Marshal(h)
	if err != nil {
		return "", err
	}

	return string(md), nil
}

// rowJSON encodes one scanned row as a JSON object keyed by column name.
// SQL NULL values are encoded as JSON null.
func rowJSON(names []string, values []sql.NullString) ([]byte, error) {
	data := make(map[string]interface{}, len(names))
	for i, v := range values {
		if !v.Valid {
			data[names[i]] = nil
			continue
		}
		data[names[i]] = v.String
	}

	return json.Marshal(data)
}

func run(cfg config) error {
	db, err := sql.Open("mysql", dsn(cfg))
	if err != nil {
		return err
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		return err
	}

	rows, err := db.Query(cfg.Query)
	if err != nil {
		return err
	}
	defer rows.Close()

	return export(rows, cfg.Parquet)
}

// export writes every row of rows into the file <name>.parquet.
func export(rows *sql.Rows, name string) error {
	names, err := rows.Columns()
	if err != nil {
		return err
	}

	types, err := rows.ColumnTypes()
	if err != nil {
		return err
	}

	columns := make([]column, len(types))
	for i, t := range types {
		nullable, _ := t.Nullable()
		columns[i] = column{Name: t.Name(), Type: t.DatabaseTypeName(), Nullable: nullable}
	}

	md, err := schema(name, columns)
	if err != nil {
		return err
	}

	fw, err := local.NewLocalFileWriter(fmt.Sprintf("%s.parquet", name))
	if err != nil {
		return err
	}
	defer fw.Close()

	pw, err := writer.NewJSONWriter(md, fw, 4)
	if err != nil {
		return err
	}

	values := make([]sql.NullString, len(names))
	scanArgs := make([]interface{}, len(values))
	for i := range values {
		scanArgs[i] = &values[i]
	}

	for rows.Next() {
		if err = rows.Scan(scanArgs...); err != nil {
			return err
		}

		data, err := rowJSON(names, values)
		if err != nil {
			return err
		}

		if err = pw.Write(string(data)); err != nil {
			return err
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}

	if err = pw.WriteStop(); err != nil {
		return err
	}

	return fw.Close()
}
