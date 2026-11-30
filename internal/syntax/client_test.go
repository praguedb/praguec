package syntax

import (
	"testing"

	"github.com/praguedb/praguec/internal/diag"
)

func TestClientParsesItsMembers(t *testing.T) {
	_, file := parseClean(t, `revision 1;
namespace Shop;

client Storefront {
  consume SlimProduct;
  consume, produce Contracts.Offer;
  produce Price;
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
	type line struct {
		name             string
		consume, produce bool
	}
	var got []line
	for _, m := range c.Members {
		got = append(got, line{m.Name.Text, m.Consume, m.Produce})
	}
	want := []line{{"SlimProduct", true, false}, {"Contracts.Offer", true, true}, {"Price", false, true}}
	if len(got) != len(want) {
		t.Fatalf("members: got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("member %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

// A member missing its `;` is reported, and the client keeps the members on
// either side of it.
func TestClientRecoversFromABadMember(t *testing.T) {
	f, file, bag := parse(t, `revision 1;
namespace Shop;

client Storefront {
  consume SlimProduct
  consume Offer;
  42;
  consume Price;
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

func TestClientVerbDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		body string
		want diag.Code
	}{
		{"no verb", "Offer;", diag.ClientMemberNoVerb},
		{"a verb twice", "consume, consume Offer;", diag.ClientVerbTwice},
		{"a comma and no verb", "consume, Offer;", diag.UnexpectedToken},
		{"a verb and no member", "consume;", diag.UnexpectedToken},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, _, bag := parse(t, "revision 1;\nnamespace Shop;\n\nclient C {\n  "+tc.body+"\n  consume Price;\n}\n")
			all := bag.All()
			if len(all) != 1 || all[0].Code != tc.want {
				t.Errorf("want one %s, got:\n%s", tc.want, diag.RenderAll(f, bag))
			}
		})
	}
}

// Either order of the two verbs is the same line.
func TestClientVerbsInEitherOrder(t *testing.T) {
	_, file := parseClean(t, "revision 1;\nnamespace Shop;\n\nclient C { produce, consume Offer; }\n")
	m := file.Decls[0].(*Client).Members[0]
	if !m.Consume || !m.Produce {
		t.Errorf("got consume=%v produce=%v, want both", m.Consume, m.Produce)
	}
}
