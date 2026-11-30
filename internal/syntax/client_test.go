package syntax

import (
	"testing"

	"github.com/praguedb/praguec/internal/diag"
)

func TestClientParsesItsMembers(t *testing.T) {
	_, file := parseClean(t, `revision 1;
namespace Shop;

client Storefront {
  SlimProduct;
  Contracts.Offer;
}
`)
	if len(file.Decls) != 1 {
		t.Fatalf("decls: got %d, want 1", len(file.Decls))
	}
	c, ok := file.Decls[0].(*Client)
	if !ok {
		t.Fatalf("decl is %T, want *Client", file.Decls[0])
	}
	if c.Name.Text != "Storefront" {
		t.Errorf("name: got %q", c.Name.Text)
	}
	var got []string
	for _, m := range c.Members {
		got = append(got, m.Name.Text)
	}
	if len(got) != 2 || got[0] != "SlimProduct" || got[1] != "Contracts.Offer" {
		t.Errorf("members: got %q, want [SlimProduct Contracts.Offer]", got)
	}
}

// A member missing its `;` is reported, and the client keeps the members on
// either side of it.
func TestClientRecoversFromABadMember(t *testing.T) {
	f, file, bag := parse(t, `revision 1;
namespace Shop;

client Storefront {
  SlimProduct
  Offer;
  42;
  Price;
}
`)
	if !bag.HasErrors() {
		t.Fatal("want a diagnostic for the missing `;` and the number")
	}
	for _, d := range bag.All() {
		if d.Code != diag.UnexpectedToken {
			t.Errorf("unexpected code %s:\n%s", d.Code, diag.RenderAll(f, bag))
		}
	}
	c := file.Decls[0].(*Client)
	if n := len(c.Members); n == 0 || c.Members[n-1].Name.Text != "Price" {
		t.Errorf("the member after the errors was lost: %+v", c.Members)
	}
}
