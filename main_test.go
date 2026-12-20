package main

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/xitongsys/parquet-go-source/local"
	"github.com/xitongsys/parquet-go/reader"
)

// fakeDriver is a minimal database/sql driver that returns a fixed result set,
// so the export can be tested end to end without a MySQL server.
type fakeDriver struct {
	columns []column
	rows    [][]driver.Value
}

type fakeConn struct{ d *fakeDriver }
type fakeStmt struct{ d *fakeDriver }
type fakeRows struct {
	d *fakeDriver
	i int
}

func (d *fakeDriver) Open(string) (driver.Conn, error) { return &fakeConn{d}, nil }

func (c *fakeConn) Prepare(string) (driver.Stmt, error) { return &fakeStmt{c.d}, nil }
func (c *fakeConn) Close() error                        { return nil }
func (c *fakeConn) Begin() (driver.Tx, error)           { return nil, errors.New("not supported") }

func (s *fakeStmt) Close() error  { return nil }
func (s *fakeStmt) NumInput() int { return -1 }
func (s *fakeStmt) Exec([]driver.Value) (driver.Result, error) {
	return nil, errors.New("not supported")
}
func (s *fakeStmt) Query([]driver.Value) (driver.Rows, error) { return &fakeRows{d: s.d}, nil }

func (r *fakeRows) Columns() []string {
	names := make([]string, len(r.d.columns))
	for i, c := range r.d.columns {
		names[i] = c.Name
	}
	return names
}

func (r *fakeRows) Close() error { return nil }

func (r *fakeRows) Next(dest []driver.Value) error {
	if r.i >= len(r.d.rows) {
		return io.EOF
	}
	copy(dest, r.d.rows[r.i])
	r.i++
	return nil
}

func (r *fakeRows) ColumnTypeDatabaseTypeName(i int) string { return r.d.columns[i].Type }

func (r *fakeRows) ColumnTypeNullable(i int) (bool, bool) { return r.d.columns[i].Nullable, true }

var fakeDrivers int

// queryFake registers a fake driver serving columns and rows and queries it.
func queryFake(t *testing.T, columns []column, rows [][]driver.Value) *sql.Rows {
	t.Helper()

	fakeDrivers++
	name := "fake" + strings.Repeat("_", fakeDrivers)
	sql.Register(name, &fakeDriver{columns: columns, rows: rows})

	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	r, err := db.Query("SELECT")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })

	return r
}

// readParquet reads back every row of a parquet file as JSON objects.
func readParquet(t *testing.T, path string) []map[string]interface{} {
	t.Helper()

	fr, err := local.NewLocalFileReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer fr.Close()

	pr, err := reader.NewParquetReader(fr, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer pr.ReadStop()

	res, err := pr.ReadByNumber(int(pr.GetNumRows()))
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}

	var out []map[string]interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}

	return out
}

func TestFieldTag(t *testing.T) {
	cases := []struct {
		in   column
		want string
	}{
		{column{"id", "INT", false}, "name=id,type=INT32"},
		{column{"id", "BIGINT", true}, "name=id,type=INT64,repetitiontype=OPTIONAL"},
		{column{"price", "DECIMAL", false}, "name=price,type=DOUBLE"},
		{column{"name", "VARCHAR", false}, "name=name,type=BYTE_ARRAY,convertedtype=UTF8"},
		{column{"at", "DATETIME", false}, "name=at,type=BYTE_ARRAY,convertedtype=UTF8"},
		{column{"doc", "JSON", false}, "name=doc,type=BYTE_ARRAY,convertedtype=UTF8,encoding=PLAIN_DICTIONARY"},
	}

	for _, c := range cases {
		if got := fieldTag(c.in); got != c.want {
			t.Errorf("fieldTag(%+v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSchema(t *testing.T) {
	got, err := schema("users", []column{{"id", "INT", false}, {"name", "VARCHAR", true}})
	if err != nil {
		t.Fatal(err)
	}

	want := `{"Tag":"name=users","Fields":[` +
		`{"Tag":"name=id,type=INT32"},` +
		`{"Tag":"name=name,type=BYTE_ARRAY,convertedtype=UTF8,repetitiontype=OPTIONAL"}]}`
	if got != want {
		t.Errorf("schema() =\n%s\nwant\n%s", got, want)
	}
}

func TestExport(t *testing.T) {
	columns := []column{
		{"id", "INT", false},
		{"total", "BIGINT", false},
		{"price", "DECIMAL", false},
		{"name", "VARCHAR", false},
	}
	rows := [][]driver.Value{
		{int64(1), int64(9000000000), "10.50", "alice"},
		{int64(2), int64(-1), "0.25", "bob"},
	}

	name := filepath.Join(t.TempDir(), "users")
	if err := export(queryFake(t, columns, rows), name); err != nil {
		t.Fatal(err)
	}

	got := readParquet(t, name+".parquet")
	want := []map[string]interface{}{
		{"Id": 1.0, "Total": 9000000000.0, "Price": 10.5, "Name": "alice"},
		{"Id": 2.0, "Total": -1.0, "Price": 0.25, "Name": "bob"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("export wrote %v, want %v", got, want)
	}
}

func TestExportNulls(t *testing.T) {
	columns := []column{
		{"id", "INT", false},
		{"age", "INT", true},
		{"name", "VARCHAR", true},
	}
	rows := [][]driver.Value{
		{int64(1), nil, nil},
		{int64(2), int64(30), "bob"},
	}

	name := filepath.Join(t.TempDir(), "users")
	if err := export(queryFake(t, columns, rows), name); err != nil {
		t.Fatal(err)
	}

	got := readParquet(t, name+".parquet")
	want := []map[string]interface{}{
		{"Id": 1.0, "Age": nil, "Name": nil},
		{"Id": 2.0, "Age": 30.0, "Name": "bob"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("export wrote %v, want %v", got, want)
	}
}

func TestExportEmptyStringIsNotNull(t *testing.T) {
	columns := []column{{"name", "VARCHAR", true}}
	rows := [][]driver.Value{{""}, {[]byte("")}, {nil}}

	name := filepath.Join(t.TempDir(), "users")
	if err := export(queryFake(t, columns, rows), name); err != nil {
		t.Fatal(err)
	}

	got := readParquet(t, name+".parquet")
	want := []map[string]interface{}{{"Name": ""}, {"Name": ""}, {"Name": nil}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("export wrote %v, want %v", got, want)
	}
}

func TestExportNumericTypes(t *testing.T) {
	columns := []column{
		{"tiny", "UNSIGNED TINYINT", false},
		{"small", "SMALLINT", false},
		{"medium", "UNSIGNED MEDIUMINT", false},
		{"year", "YEAR", false},
		{"uint", "UNSIGNED INT", false},
		{"ubig", "UNSIGNED BIGINT", false},
		{"ratio", "FLOAT", false},
	}
	rows := [][]driver.Value{
		{"255", "-32768", "16777215", "2024", "4294967295", "18446744073709551615", "0.5"},
	}

	name := filepath.Join(t.TempDir(), "numbers")
	if err := export(queryFake(t, columns, rows), name); err != nil {
		t.Fatal(err)
	}

	got := readParquet(t, name+".parquet")
	// UNSIGNED BIGINT is stored as INT64 annotated UINT_64: the raw int64 of
	// 18446744073709551615 is -1, which readers turn back into the unsigned value.
	want := []map[string]interface{}{{
		"Tiny": 255.0, "Small": -32768.0, "Medium": 16777215.0, "Year": 2024.0,
		"Uint": 4294967295.0, "Ubig": -1.0, "Ratio": 0.5,
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("export wrote %v, want %v", got, want)
	}
}

func TestDSN(t *testing.T) {
	cfg := config{
		User:     "root",
		Password: "p@ss:w/rd)/x?y",
		Host:     "db.local",
		Port:     3307,
		Database: "shop",
	}

	got, err := mysql.ParseDSN(dsn(cfg))
	if err != nil {
		t.Fatalf("dsn(%+v) is not a valid DSN: %s", cfg, err)
	}

	if got.User != cfg.User || got.Passwd != cfg.Password || got.Addr != "db.local:3307" ||
		got.DBName != cfg.Database || !got.MultiStatements {
		t.Errorf("dsn(%+v) parsed as %+v", cfg, got)
	}
}
