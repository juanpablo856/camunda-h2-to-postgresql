package main

import "testing"

func TestProcessSQLChunk(t *testing.T) {
	cases := []struct{ in, want string }{
		// H2 Script with -options columns
		{`INSERT INTO "PUBLIC"."ACT_GE_BYTEARRAY"("ID_", "BYTES_") VALUES('1', X'CAFE');`,
			`INSERT INTO ACT_GE_BYTEARRAY(ID_, BYTES_) VALUES('1', E'\\xCAFE');`},
		// H2 Script without columns: the case removeSchemaSuffix targeted
		{`INSERT INTO "PUBLIC"."ACT_GE_PROPERTY" VALUES('schema.version', 'fox', 1);`,
			`INSERT INTO ACT_GE_PROPERTY VALUES('schema.version', 'fox', 1);`},
		// Double quotes inside string literals are data (JSON variable) and must survive
		{`INSERT INTO "PUBLIC"."ACT_RU_VARIABLE"("ID_", "TEXT_") VALUES('1', '{"name":"Ana"}');`,
			`INSERT INTO ACT_RU_VARIABLE(ID_, TEXT_) VALUES('1', '{"name":"Ana"}');`},
		// Same, with a SQL-escaped single quote: the stored value is {"name":"O'Brien"}
		{`INSERT INTO "PUBLIC"."ACT_RU_VARIABLE"("ID_", "TEXT_") VALUES('2', '{"name":"O''Brien"}');`,
			`INSERT INTO ACT_RU_VARIABLE(ID_, TEXT_) VALUES('2', '{"name":"O''Brien"}');`},
	}
	for _, c := range cases {
		if got := processSQLChunk([]string{c.in}); got != c.want {
			t.Errorf("got  %s\nwant %s", got, c.want)
		}
	}
}
