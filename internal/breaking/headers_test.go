package breaking

import (
	"slices"
	"testing"

	"github.com/praguedb/praguec/internal/diag"
)

// setting has three tagless header members, which all read tag 0: the shape
// of tenancy's PlatformSetting, whose docs-only change was reported as three
// breaks because the members were paired by that 0.
const setting = head + `table Setting {
  key int64 id = 1;
  string value = 2;
  int32 schema_version [header("schema-version", doc: "The version.")];
  uuid setting_type [header("setting-type", doc: "The type.")];
  string tenant_id [header("tenant-id")];
}
`

// bumpOf is the release mod release would cut: major for a break at the
// source level, minor for a schema change, patch for a doc change.
func bumpOf(t *testing.T, base, cur string) (string, []diag.Code) {
	t.Helper()
	breaks := codes(t, base, cur, Source)
	if len(breaks) > 0 {
		return "major", breaks
	}
	bump := ""
	for _, c := range Changes(schema(t, base), schema(t, cur)) {
		switch {
		case c.Level == SchemaChange:
			bump = "minor"
		case c.Level == DocChange && bump == "":
			bump = "patch"
		}
	}
	return bump, nil
}

func TestHeaderMembersPairByTheirHeader(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cur   string
		bump  string
		codes []diag.Code
	}{
		{"unchanged", setting, "", nil},
		{"the header docs changed", replace(replace(setting, `doc: "The version."`, `doc: "Which version."`), `doc: "The type."`, `doc: "Which type."`), "patch", nil},
		{"a member doc changed", replace(setting, "  uuid setting_type", "  /// The setting's type.\n  uuid setting_type"), "patch", nil},
		{"reordered", head + `table Setting {
  key int64 id = 1;
  string value = 2;
  string tenant_id [header("tenant-id")];
  uuid setting_type [header("setting-type", doc: "The type.")];
  int32 schema_version [header("schema-version", doc: "The version.")];
}
`, "", nil},
		{"renamed, same header", replace(setting, "uuid setting_type", "uuid kind"), "major", []diag.Code{diag.FieldRenamed}},
		{"the header string changed", replace(setting, `"setting-type"`, `"x-setting-type"`), "major", []diag.Code{diag.EnrichmentChanged}},
		{"the type changed", replace(setting, "uuid setting_type", "string setting_type"), "major", []diag.Code{diag.FieldTypeChanged}},
		{"a header added", replace(setting, "  string tenant_id", "  string? region [header(\"region\")];\n  string tenant_id"), "minor", nil},
		{"a header removed", replace(setting, "  string tenant_id [header(\"tenant-id\")];\n", ""), "major", []diag.Code{diag.FieldRemoved}},
		{"the header constant renamed", replace(setting, `[header("tenant-id")]`, `[header("tenant-id", const: "Tenant")]`), "minor", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bump, got := bumpOf(t, setting, tc.cur)
			if bump != tc.bump || !slices.Equal(got, tc.codes) {
				t.Errorf("bump %q with breaks %v, want %q with %v", bump, got, tc.bump, tc.codes)
			}
		})
	}
}

// The wire-level breaks: a header string or a type is what a running reader
// feels; a rename is not.
func TestHeaderBreaksAtTheWireLevel(t *testing.T) {
	if got := codes(t, setting, replace(setting, `"setting-type"`, `"x-setting-type"`), Wire); !slices.Equal(got, []diag.Code{diag.EnrichmentChanged}) {
		t.Errorf("header string: %v", got)
	}
	if got := codes(t, setting, replace(setting, "uuid setting_type", "uuid kind"), Wire); len(got) != 0 {
		t.Errorf("rename: %v", got)
	}
}

// A tagless member that gains a tag is still written from the header and is
// now on the wire as well: old messages lack the tag and the header fills the
// member, and an old reader ignores the tag. A schema change, not a break, and
// never a pairing by tag 0.
func TestATaglessMemberThatGainsATag(t *testing.T) {
	cur := replace(setting, `string tenant_id [header("tenant-id")];`, `string tenant_id = 3 [header("tenant-id")];`)
	if bump, got := bumpOf(t, setting, cur); bump != "minor" || len(got) != 0 {
		t.Errorf("bump %q with breaks %v, want minor with none", bump, got)
	}
}

// A key may be a tagless header member, or have one as a part. Moving the key
// between two of them is a key change, though both read tag 0.
func TestATaglessKeyIsComparedByItsHeader(t *testing.T) {
	base := head + `table T {
  key string id [header("x-id")];
  string other [header("x-other")];
  string a = 1;
}
table U {
  key key = 1 (a, b);
  string a [header("x-a")];
  string c [header("x-c")];
  string b = 2;
}
`
	for _, tc := range []struct{ name, cur string }{
		{"single", replace(replace(base, `key string id [header("x-id")];`, `string id [header("x-id")];`), `string other [header("x-other")];`, `key string other [header("x-other")];`)},
		{"composite", replace(base, "key key = 1 (a, b);", "key key = 1 (c, b);")},
	} {
		if got := codes(t, base, tc.cur, Source); !slices.Contains(got, diag.KeyChanged) {
			t.Errorf("%s: breaks %v, want a KeyChanged", tc.name, got)
		}
	}
	if got := codes(t, base, base, Source); len(got) != 0 {
		t.Errorf("unchanged: %v", got)
	}
}

// `[topic(...)]` is compared by what it says: its `doc:` is a doc change, a
// patch, like a header's; its constant and the topic itself are the schema's.
func TestTopicDocIsAPatch(t *testing.T) {
	const base = head + `table Setting [topic("settings", const: "SettingsTopic")] {
  key int64 id = 1;
}
`
	for _, tc := range []struct{ name, cur, bump string }{
		{"unchanged", base, ""},
		{"doc added", replace(base, `const: "SettingsTopic")`, `const: "SettingsTopic", doc: "Where settings arrive.")`), "patch"},
		{"empty doc added", replace(base, `const: "SettingsTopic")`, `const: "SettingsTopic", doc: "")`), "patch"},
		{"constant renamed", replace(base, `"SettingsTopic"`, `"SettingTopic"`), "minor"},
		{"topic changed", replace(base, `"settings"`, `"settings.v2"`), "major"},
		{"topic dropped", replace(base, ` [topic("settings", const: "SettingsTopic")]`, ""), "major"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if bump, codes := bumpOf(t, base, tc.cur); bump != tc.bump {
				t.Errorf("bump = %q (%v), want %q", bump, codes, tc.bump)
			}
		})
	}
}

// A table moved to another topic breaks a running reader: the producer and
// the consumer on different versions no longer meet.
func TestATopicMovedOrDroppedBreaksAtTheWireLevel(t *testing.T) {
	const base = head + "table T [topic(\"t\")] { key int64 id = 1; }\nview V of T { id; }\n"
	for name, cur := range map[string]string{
		"renamed": replace(base, `"t"`, `"t.v2"`),
		"dropped": replace(base, ` [topic("t")]`, ""),
	} {
		for _, level := range []Level{Source, Wire} {
			if got := codes(t, base, cur, level); !slices.Equal(got, []diag.Code{diag.TopicChanged}) {
				t.Errorf("%s, level %v: %v, want exactly one TopicChanged", name, level, got)
			}
		}
	}
	// Added where there was none: nobody read it before, so no break.
	if got := codes(t, replace(base, ` [topic("t")]`, ""), base, Wire); len(got) != 0 {
		t.Errorf("a topic added: %v, want no break", got)
	}
}
