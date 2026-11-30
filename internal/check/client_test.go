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
  consume SlimProduct;
  consume, produce Shop.Contracts.Offer;
  produce Listing;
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
	if len(cl.Consumes) != 2 || cl.Consumes[0].Name != "SlimProduct" || cl.Consumes[1].Name != "Offer" {
		t.Fatalf("consumes: %v", cl.Consumes)
	}
	if len(cl.Produces) != 2 || cl.Produces[0].Name != "Offer" || cl.Produces[1].Name != "Listing" {
		t.Fatalf("produces: %v", cl.Produces)
	}
	for _, d := range cl.Consumes {
		if !d.Cached {
			t.Errorf("%s is consumed but not Cached", d.Name)
		}
	}
	shop := schema.File("shop.prague")
	if shop.Decl("Product").Cached {
		t.Error("Product is not listed, only a view of it, and must not be Cached")
	}
	if shop.Decl("Listing").Cached {
		t.Error("Listing is only produced, and must not be Cached")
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
		{"unknown member", "client C { consume Nope; }", []diag.Code{diag.ClientMemberNotFound}},
		{"an enum", "client C { consume Status; }", []diag.Code{diag.ClientMemberNotACache}},
		{"a record", "client C { consume Price; }", []diag.Code{diag.ClientMemberNotACache}},
		{"a view of a record", "view P of Price { amount; }\nclient C { consume P; }", []diag.Code{diag.ClientMemberNotACache}},
		{"a view without the key", "view P of Product { name; }\nclient C { consume P; }", []diag.Code{diag.ClientMemberNotACache}},
		{"listed twice", "client C { consume Offer; consume Offer; }", []diag.Code{diag.ClientMemberTwice}},
		{"consumed and produced on two lines", "client C { consume Offer; produce Offer; }", []diag.Code{diag.ClientMemberTwice}},
		{"two views of one table", "view A of Product { id; }\nview B of Product { id; name; }\nclient C { consume A; consume B; }", []diag.Code{diag.ClientTopicTwice}},
		{"a table and its view", "view A of Product { id; }\nclient C { consume Product; consume A; }", []diag.Code{diag.ClientTopicTwice}},
		{"two tables, one topic", "client C { consume Product; consume Listing; }", []diag.Code{diag.ClientTopicTwice}},
		{"producing a view", "view A of Product { id; }\nclient C { produce A; }", []diag.Code{diag.ClientCannotProduce}},
		{"consuming and producing a view", "view A of Product { id; }\nclient C { consume, produce A; }", []diag.Code{diag.ClientCannotProduce}},
		{"producing a record", "client C { produce Price; }", []diag.Code{diag.ClientCannotProduce}},
		{"producing an enum", "client C { produce Status; }", []diag.Code{diag.ClientCannotProduce}},
		{"empty", "client C { }", []diag.Code{diag.ClientEmpty}},
		{"two of one name", "client C { consume Offer; }\nclient C { consume Product; }", []diag.Code{diag.DuplicateClient}},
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
		"a.prague":    "revision 1;\nnamespace Shop.Contracts;\n\nimport \"shop.prague\";\n\nclient C { consume Offer; }\n",
		"b.prague":    "revision 1;\nnamespace Shop.Contracts;\n\nimport \"shop.prague\";\n\nclient C { consume Product; }\n",
	})
	assertCodes(t, set, bag, diag.DuplicateClient)
}

// Two clients may list the same cache: each is a registration, and the
// runtime registers the cache once. Producing a table both consume is fine.
func TestClientsMayShareAMember(t *testing.T) {
	checkClean(t, clientFiles(`revision 1;
namespace Shop.Reader;

import "shop.prague";

client A { consume Offer; consume Product; }
client B { consume, produce Offer; }
`))
}

// Producing two tables that share a topic is not a cache conflict: nothing is
// loaded from what a client produces.
func TestProducedTablesMayShareATopic(t *testing.T) {
	checkClean(t, clientFiles(`revision 1;
namespace Shop.Reader;

import "shop.prague";

client Writer { produce Product; produce Listing; }
`))
}

// A view that keeps a composite key keeps every part of it: the key is a
// name over its parts, and the C# tuple is built from them.
func TestAViewKeepsEveryPartOfACompositeKey(t *testing.T) {
	ticket := "revision 1;\nnamespace Shop;\n\ntable Ticket { key key = 1 (show_id, seat); int64 show_id = 2; int32 seat = 3; string row = 4; }\n"
	checkClean(t, map[string]string{"a.prague": ticket + "view SlimTicket of Ticket { key; show_id; seat; }\n"})
	checkClean(t, map[string]string{"a.prague": ticket + "view NoKey of Ticket { show_id; row; }\n"})
	for _, view := range []string{
		"view SlimTicket of Ticket { key; show_id; }\n",
		"view SlimTicket of Ticket { key; }\n",
		"view SlimTicket of Ticket { key as id; seat; }\n",
	} {
		set, _, bag := checkSet(t, map[string]string{"a.prague": ticket + view})
		assertCodes(t, set, bag, diag.ViewKeyPartMissing)
	}
}
