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
	}
	for _, c := range cases {
		if got := processSQLChunk([]string{c.in}); got != c.want {
			t.Errorf("got  %s\nwant %s", got, c.want)
		}
	}
}
