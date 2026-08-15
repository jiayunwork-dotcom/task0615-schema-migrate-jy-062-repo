package sqlparser

import "testing"

func TestParseCreateTable_NotNullColumn(t *testing.T) {
	p := NewParser()
	if err := p.ParseCreateTable(`CREATE TABLE t (id INTEGER NOT NULL, name TEXT)`); err != nil {
		t.Fatal(err)
	}
	tbl, ok := p.GetTable("t")
	if !ok {
		t.Fatal("missing table t")
	}
	for _, col := range tbl.Columns {
		if col.Name == "id" {
			if col.Nullable {
				t.Fatal("id NOT NULL should have Nullable=false")
			}
			return
		}
	}
	t.Fatal("column id not found")
}
