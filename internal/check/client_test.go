package check

import (
	"testing"

	"github.com/praguedb/praguec/internal/diag"
)

const clientShop = `revision 1;
namespace Shop.Contracts;

enum Status { ACTIVE = 0; }

record Price { decimal(4) amount = 1; }

table Product [topic("products")] {
  key int64 id = 1;
  string name = 2;
  Status status = 3;
}

table Offer {
  key key = 1 (product_id, seller_id);
  int64 product_id = 2;
  int64 seller_id = 3;
}

table Listing [topic("products")] {
  key int64 id = 1;
}
`

func clientFiles(reader string) map[string]string {
	return map[string]string{"shop.prague": clientShop, "reader.prague": reader}
}

func TestClientResolvesTablesAndViews(t *testing.T) {
	schema := checkClean(t, clientFiles(`revision 1;
namespace Shop.Reader;

import "shop.prague";

view SlimProduct of Product {
  id;
  name;
}

/// What the storefront reads.
client Storefront {
  SlimProduct;
  Shop.Contracts.Offer;
}
`))
	reader := schema.File("reader.prague")
	if len(reader.Clients) != 1 {
		t.Fatalf("clients: got %d, want 1", len(reader.Clients))
	}
	cl := reader.Clients[0]
	if cl.Name != "Storefront" || cl.Doc != "What the storefront reads." {
		t.Errorf("client: got name %q doc %q", cl.Name, cl.Doc)
	}
	if len(cl.Members) != 2 || cl.Members[0].Name != "SlimProduct" || cl.Members[1].Name != "Offer" {
		t.Fatalf("members: %v", cl.Members)
	}
	for _, d := range cl.Members {
		if !d.Cached {
			t.Errorf("%s is listed but not Cached", d.Name)
		}
	}
	if p := schema.File("shop.prague").Decl("Product"); p.Cached {
		t.Error("Product is not listed, only a view of it, and must not be Cached")
	}
	if len(reader.Decls) != 1 {
		t.Errorf("a client must not appear among the declarations: %d decls", len(reader.Decls))
	}
}

func TestClientDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		body string
		want []diag.Code
	}{
		{"unknown member", "client C { Nope; }", []diag.Code{diag.ClientMemberNotFound}},
		{"an enum", "client C { Status; }", []diag.Code{diag.ClientMemberNotACache}},
		{"a record", "client C { Price; }", []diag.Code{diag.ClientMemberNotACache}},
		{"a view of a record", "view P of Price { amount; }\nclient C { P; }", []diag.Code{diag.ClientMemberNotACache}},
		{"a view without the key", "view P of Product { name; }\nclient C { P; }", []diag.Code{diag.ClientMemberNotACache}},
		{"listed twice", "client C { Offer; Offer; }", []diag.Code{diag.ClientTopicTwice}},
		{"two views of one table", "view A of Product { id; }\nview B of Product { id; name; }\nclient C { A; B; }", []diag.Code{diag.ClientTopicTwice}},
		{"a table and its view", "view A of Product { id; }\nclient C { Product; A; }", []diag.Code{diag.ClientTopicTwice}},
		{"two tables, one topic", "client C { Product; Listing; }", []diag.Code{diag.ClientTopicTwice}},
		{"empty", "client C { }", []diag.Code{diag.ClientEmpty}},
		{"two of one name", "client C { Offer; }\nclient C { Product; }", []diag.Code{diag.DuplicateClient}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set, _, bag := checkSet(t, clientFiles("revision 1;\nnamespace Shop.Reader;\n\nimport \"shop.prague\";\n\n"+tc.body+"\n"))
			assertCodes(t, set, bag, tc.want...)
		})
	}
}

// Two clients of one name in two files of one namespace would emit one class.
func TestClientNamesAreUniquePerNamespace(t *testing.T) {
	set, _, bag := checkSet(t, map[string]string{
		"shop.prague": clientShop,
		"a.prague":    "revision 1;\nnamespace Shop.Contracts;\n\nimport \"shop.prague\";\n\nclient C { Offer; }\n",
		"b.prague":    "revision 1;\nnamespace Shop.Contracts;\n\nimport \"shop.prague\";\n\nclient C { Product; }\n",
	})
	assertCodes(t, set, bag, diag.DuplicateClient)
}

// Two clients may list the same cache: each is a registration, and the
// runtime registers the cache once.
func TestClientsMayShareAMember(t *testing.T) {
	checkClean(t, clientFiles(`revision 1;
namespace Shop.Reader;

import "shop.prague";

client A { Offer; Product; }
client B { Offer; }
`))
}
