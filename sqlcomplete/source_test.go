package sqlcomplete

import (
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/erd"
)

func sourceSchema() *erd.Schema {
	cols := func(names ...string) (out []*erd.Column) {
		for _, n := range names {
			out = append(out, &erd.Column{Name: n})
		}
		return out
	}
	return &erd.Schema{Tables: []*erd.Table{
		{Schema: "public", Name: "orders", Cols: cols("id", "customer_id", "total")},
		{Schema: "shop", Name: "orders", Cols: cols("id", "sku")},
		{Schema: "public", Name: "Mixed", Cols: cols("Id", "id")},
		{Schema: "audit", Name: "log", Cols: cols("id")},
	}}
}

func TestSourceOf(t *testing.T) {
	// want is "schema.table: its column for each of the result's", or "" for a
	// statement that is not one table's
	for _, c := range []struct{ stmt, columns, want string }{
		{"SELECT * FROM orders", "id,customer_id,total", "public.orders: id,customer_id,total"},
		{"select * from orders limit 100;", "id,customer_id,total", "public.orders: id,customer_id,total"},
		{"SELECT o.id, customer_id AS buyer, total * 2, o.total t FROM public.orders AS o WHERE id IN (SELECT id FROM audit.log)",
			"id,buyer,?column?,t", "public.orders: id,customer_id,,total"},
		{"SELECT o.*, count(*) OVER () n FROM orders o ORDER BY 1", "id,customer_id,total,n", "public.orders: id,customer_id,total,"},
		{"SELECT * FROM shop.orders", "id,sku", "shop.orders: id,sku"},
		{"SELECT DISTINCT customer_id FROM ONLY orders", "customer_id", "public.orders: customer_id"},
		{"SELECT DISTINCT ON (customer_id, id) customer_id, id FROM orders", "customer_id,id", "public.orders: customer_id,id"},
		{"SELECT customer_id, sum(total) FROM orders GROUP BY customer_id", "customer_id,sum", "public.orders: customer_id,"},
		{"SELECT id IS DISTINCT FROM 3, id FROM orders", "?column?,id", "public.orders: ,id"},
		{"SELECT EXTRACT(year FROM at), id::text, id FROM ORDERS", "extract,id,id", "public.orders: ,,id"},
		{`SELECT "Id", id, ID FROM "Mixed"`, "Id,id,id", "public.Mixed: Id,id,id"},
		{"-- all of them\nSELECT /* these */ id FROM orders -- end", "id", "public.orders: id"},

		// the catalog is not the one the result came from
		{"SELECT * FROM orders", "id,customer_id,total,added", "public.orders: -"},
		{"SELECT * FROM orders", "id,total,customer_id", "public.orders: -"},
		// known as one table's, but not to the catalog, or not on the path
		{"SELECT * FROM nosuch", "id", "nosuch: -"},
		{"SELECT * FROM log", "id", "log: -"},
		{"SELECT * FROM mixed", "id", "mixed: -"},

		{"SELECT * FROM orders o JOIN log l ON l.id = o.id", "id,id", ""},
		{"SELECT * FROM orders, log", "id,id", ""},
		{"SELECT * FROM orders o, log", "id,id", ""},
		{"SELECT id FROM orders UNION SELECT id FROM log", "id", ""},
		{"WITH o AS (SELECT 1 id) SELECT * FROM o", "id", ""},
		{"SELECT * FROM (SELECT * FROM orders) o", "id", ""},
		{"SELECT * FROM generate_series(1, 3)", "generate_series", ""},
		{"SELECT * FROM generate_series(1, 3) id", "id", ""},
		{"SELECT 1", "?column?", ""},
		{"INSERT INTO orders SELECT * FROM shop.orders", "id", ""},
		{"UPDATE orders SET id = 1 RETURNING id", "id", ""},
		{"SHOW search_path", "search_path", ""},
		{"SELECT * FROM", "id", ""},
		{"", "", ""},
	} {
		src, ok := SourceOf(c.stmt, strings.Split(c.columns, ","), sourceSchema(), nil, "postgres")
		got := ""
		if ok {
			got = src.Name
			if src.Table != nil {
				got = src.Table.Schema + "." + src.Table.Name
			}
			got += ": "
			if src.Cols == nil {
				got += "-"
			}
			got += strings.Join(src.Cols, ",")
		}
		if got != c.want {
			t.Errorf("%s\n got %q\nwant %q", c.stmt, got, c.want)
		}
	}

	// a search path of its own
	if src, _ := SourceOf("SELECT id FROM log", []string{"id"}, sourceSchema(), []string{"shop", "audit"}, "postgres"); src.Table == nil || src.Table.Schema != "audit" {
		t.Errorf("on the path: %+v", src)
	}
	// MySQL and SQLite overlook a name's case, and have one schema
	one := &erd.Schema{Tables: []*erd.Table{{Schema: "app", Name: "Orders", Cols: []*erd.Column{{Name: "ID"}}}}}
	if src, _ := SourceOf("SELECT o.id FROM `orders` o", []string{"id"}, one, nil, "mysql"); src.Name != "`orders`" || strings.Join(src.Cols, ",") != "ID" {
		t.Errorf("mysql: %+v", src)
	}
	// with no catalog yet, the table's name is still known
	if src, ok := SourceOf(`SELECT * FROM shop."Order Lines" l`, []string{"id"}, nil, nil, "postgres"); !ok || src.Name != `shop."Order Lines"` || src.Table != nil {
		t.Errorf("no catalog: %+v, %v", src, ok)
	}
}
