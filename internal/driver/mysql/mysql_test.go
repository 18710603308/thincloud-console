package mysql

import (
	"testing"
	"time"
)

func TestStartsWithReadOnly(t *testing.T) {
	cases := map[string]bool{
		"select 1":                true,
		"SELECT * FROM t":         true,
		"show databases":          true,
		"describe t":              true,
		"desc t":                  true,
		"explain select * from t": true,
		"WITH x AS (SELECT 1) SELECT * FROM x": true,
		"insert into t values (1)":              false,
		"update t set a=1":                      false,
		"delete from t":                         false,
		"drop table t":                         false,
		"CREATE TABLE t (id int)":               false,
	}
	for sql, want := range cases {
		if got := startsWithReadOnly(sql); got != want {
			t.Errorf("startsWithReadOnly(%q) = %v, want %v", sql, got, want)
		}
	}
}

func TestNormalize(t *testing.T) {
	ts := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		in, want any
	}{
		{nil, nil},
		{[]byte("hello"), "hello"},
		{ts, ts.Format(time.RFC3339Nano)},
		{42, 42},
		{"str", "str"},
	}
	for _, c := range cases {
		if got := normalize(c.in); got != c.want {
			t.Errorf("normalize(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
