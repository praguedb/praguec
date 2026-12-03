package diag

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/praguedb/praguec/internal/source"
)

// Every code and the number it has shipped with, written out. codes.go opens
// with the promise that a code keeps its number forever and that a retired one
// is never reused, and until now nothing held it: the suite compared codes to
// each other, so renumbering the whole file -- or giving a new code a number an
// old one already had -- changed nothing a test could see.
//
// The numbers are literals rather than `Code.String()` of the constant beside
// them, because reading the constant would only ask it whether it agrees with
// itself. This table is the oracle; codes.go is what is under test.
var wantCodeNumbers = []struct {
	name string
	code Code
	want string
}{
	{"UnterminatedBlockComment", UnterminatedBlockComment, "PRAGUEC0001"},
	{"UnterminatedString", UnterminatedString, "PRAGUEC0002"},
	{"UnexpectedCharacter", UnexpectedCharacter, "PRAGUEC0003"},
	{"IntegerOutOfRange", IntegerOutOfRange, "PRAGUEC0004"},

	{"MissingRevision", MissingRevision, "PRAGUEC0100"},
	{"RevisionNotFirst", RevisionNotFirst, "PRAGUEC0101"},
	{"UnsupportedRevision", UnsupportedRevision, "PRAGUEC0102"},
	{"DuplicateRevision", DuplicateRevision, "PRAGUEC0103"},
	{"MissingNamespace", MissingNamespace, "PRAGUEC0104"},
	{"DuplicateNamespace", DuplicateNamespace, "PRAGUEC0105"},
	{"ImportNotInHeader", ImportNotInHeader, "PRAGUEC0106"},
	{"ImportNotFound", ImportNotFound, "PRAGUEC0107"},
	{"ImportAmbiguous", ImportAmbiguous, "PRAGUEC0108"},
	{"ImportOutsidePublished", ImportOutsidePublished, "PRAGUEC0109"},

	{"UnexpectedToken", UnexpectedToken, "PRAGUEC0200"},
	{"UnknownDeclaration", UnknownDeclaration, "PRAGUEC0201"},
	{"KeyNotAllowed", KeyNotAllowed, "PRAGUEC0202"},
	{"ViewSourceMissing", ViewSourceMissing, "PRAGUEC0203"},
	{"DuplicateDeclaration", DuplicateDeclaration, "PRAGUEC0204"},
	{"ViewSourceNotFound", ViewSourceNotFound, "PRAGUEC0205"},
	{"ViewSourceNotSelectable", ViewSourceNotSelectable, "PRAGUEC0206"},
	{"BuiltinTypeDeclared", BuiltinTypeDeclared, "PRAGUEC0207"},
	{"EnumBackingNotInteger", EnumBackingNotInteger, "PRAGUEC0208"},
	{"EnumValueIsReserved", EnumValueIsReserved, "PRAGUEC0209"},
	{"MalformedExtern", MalformedExtern, "PRAGUEC0210"},
	{"ExternMisused", ExternMisused, "PRAGUEC0211"},

	{"TagOutOfRange", TagOutOfRange, "PRAGUEC0300"},
	{"PrecisionNotAllowed", PrecisionNotAllowed, "PRAGUEC0301"},
	{"PrecisionRequired", PrecisionRequired, "PRAGUEC0302"},
	{"DuplicateTag", DuplicateTag, "PRAGUEC0303"},
	{"TagIsReserved", TagIsReserved, "PRAGUEC0304"},
	{"ReservedRangeReversed", ReservedRangeReversed, "PRAGUEC0305"},
	{"TypeArgumentCountWrong", TypeArgumentCountWrong, "PRAGUEC0306"},
	{"TypeArgumentsNotAllowed", TypeArgumentsNotAllowed, "PRAGUEC0307"},
	{"TagInViewMember", TagInViewMember, "PRAGUEC0308"},
	{"ScalarInViewMember", ScalarInViewMember, "PRAGUEC0309"},
	{"DuplicateMember", DuplicateMember, "PRAGUEC0310"},
	{"UnknownType", UnknownType, "PRAGUEC0311"},
	{"NoSuchMember", NoSuchMember, "PRAGUEC0312"},
	{"NarrowingNotAView", NarrowingNotAView, "PRAGUEC0313"},
	{"NarrowingSourceMismatch", NarrowingSourceMismatch, "PRAGUEC0314"},
	{"AliasTargetNotFound", AliasTargetNotFound, "PRAGUEC0315"},
	{"CompositeKeyPartNotFound", CompositeKeyPartNotFound, "PRAGUEC0316"},
	{"RelationTargetNotFound", RelationTargetNotFound, "PRAGUEC0317"},
	{"RelationTargetNotATable", RelationTargetNotATable, "PRAGUEC0318"},
	{"EnrichmentOutsideTable", EnrichmentOutsideTable, "PRAGUEC0319"},
	{"HeaderTypeUnsupported", HeaderTypeUnsupported, "PRAGUEC0320"},
	{"TimestampTypeUnsupported", TimestampTypeUnsupported, "PRAGUEC0321"},
	{"ConflictingEnrichment", ConflictingEnrichment, "PRAGUEC0322"},
	{"FieldWithoutTag", FieldWithoutTag, "PRAGUEC0323"},
	{"UnionOfNotAnEnum", UnionOfNotAnEnum, "PRAGUEC0324"},
	{"NoSuchArm", NoSuchArm, "PRAGUEC0325"},
	{"DuplicateArm", DuplicateArm, "PRAGUEC0326"},
	{"RawOutsideUnion", RawOutsideUnion, "PRAGUEC0327"},
	{"EnumMemberOutOfRange", EnumMemberOutOfRange, "PRAGUEC0328"},
	{"KeepCaseSpellingNotKept", KeepCaseSpellingNotKept, "PRAGUEC0330"},
	{"UnionDiscriminantTooWide", UnionDiscriminantTooWide, "PRAGUEC0329"},
	{"IndexOutsideView", IndexOutsideView, "PRAGUEC0331"},
	{"DuplicateIndex", DuplicateIndex, "PRAGUEC0332"},
	{"UniqueOutsideSource", UniqueOutsideSource, "PRAGUEC0333"},
	{"IndexTypeUnsupported", IndexTypeUnsupported, "PRAGUEC0334"},
	{"RelationTypeMismatch", RelationTypeMismatch, "PRAGUEC0335"},
	{"RelationViewAmbiguous", RelationViewAmbiguous, "PRAGUEC0336"},
	{"IndexOnForeignKey", IndexOnForeignKey, "PRAGUEC0338"},
	{"IndexConflictsWithForeignKey", IndexConflictsWithForeignKey, "PRAGUEC0339"},
	{"NamesOutsideEnum", NamesOutsideEnum, "PRAGUEC0340"},
	{"ClientMemberNotFound", ClientMemberNotFound, "PRAGUEC0341"},
	{"ClientMemberNotACache", ClientMemberNotACache, "PRAGUEC0342"},
	{"ClientTopicTwice", ClientTopicTwice, "PRAGUEC0343"},
	{"DuplicateClient", DuplicateClient, "PRAGUEC0344"},
	{"ClientEmpty", ClientEmpty, "PRAGUEC0345"},
	{"ClientMemberNoVerb", ClientMemberNoVerb, "PRAGUEC0346"},
	{"ClientVerbTwice", ClientVerbTwice, "PRAGUEC0347"},
	{"ClientCannotProduce", ClientCannotProduce, "PRAGUEC0348"},
	{"ClientMemberTwice", ClientMemberTwice, "PRAGUEC0349"},
	{"ClientTableReadTwice", ClientTableReadTwice, "PRAGUEC0350"},
	{"ViewKeyPartMissing", ViewKeyPartMissing, "PRAGUEC0351"},
	{"TableWithoutKey", TableWithoutKey, "PRAGUEC0352"},
	{"ClientMemberNameClash", ClientMemberNameClash, "PRAGUEC0353"},
	{"MalformedNames", MalformedNames, "PRAGUEC0412"},
	{"MalformedDefault", MalformedDefault, "PRAGUEC0413"},
	{"TopicOutsideTable", TopicOutsideTable, "PRAGUEC0337"},

	{"AnnotationNotAllowed", AnnotationNotAllowed, "PRAGUEC0400"},
	{"UnknownAnnotationPrefix", UnknownAnnotationPrefix, "PRAGUEC0401"},
	{"UnknownAnnotation", UnknownAnnotation, "PRAGUEC0402"},
	{"UnterminatedAnnotation", UnterminatedAnnotation, "PRAGUEC0403"},
	{"MalformedRelation", MalformedRelation, "PRAGUEC0404"},
	{"MalformedHeader", MalformedHeader, "PRAGUEC0405"},
	{"MalformedFromTimestamp", MalformedFromTimestamp, "PRAGUEC0406"},
	{"MalformedIndex", MalformedIndex, "PRAGUEC0407"},
	{"MalformedDocComment", MalformedDocComment, "PRAGUEC0408"},
	{"OrphanDocComment", OrphanDocComment, "PRAGUEC0409"},
	{"InheritDocUnresolved", InheritDocUnresolved, "PRAGUEC0411"},
	{"MalformedTopic", MalformedTopic, "PRAGUEC0410"},
	{"DeclarationRemoved", DeclarationRemoved, "PRAGUEC1000"},
	{"DeclarationKindChanged", DeclarationKindChanged, "PRAGUEC1001"},
	{"FieldRemoved", FieldRemoved, "PRAGUEC1002"},
	{"FieldTypeChanged", FieldTypeChanged, "PRAGUEC1003"},
	{"FieldPresenceWidened", FieldPresenceWidened, "PRAGUEC1004"},
	{"FieldRenamed", FieldRenamed, "PRAGUEC1005"},
	{"FieldTagChanged", FieldTagChanged, "PRAGUEC1006"},
	{"ReservationRemoved", ReservationRemoved, "PRAGUEC1007"},
	{"KeyChanged", KeyChanged, "PRAGUEC1008"},
	{"EnumMemberRemoved", EnumMemberRemoved, "PRAGUEC1009"},
	{"EnumMemberRenumbered", EnumMemberRenumbered, "PRAGUEC1010"},
	{"EnumMemberRenamed", EnumMemberRenamed, "PRAGUEC1011"},
	{"EnumBackingChanged", EnumBackingChanged, "PRAGUEC1012"},
	{"UnionArmRemoved", UnionArmRemoved, "PRAGUEC1013"},
	{"UnionArmTypeChanged", UnionArmTypeChanged, "PRAGUEC1014"},
	{"UnionDiscriminantChanged", UnionDiscriminantChanged, "PRAGUEC1015"},
	{"EnrichmentChanged", EnrichmentChanged, "PRAGUEC1016"},
	{"TopicChanged", TopicChanged, "PRAGUEC1017"},

	{"NotYetImplemented", NotYetImplemented, "PRAGUEC0900"},
}

// A code keeps its number, and a number names one fact. Both halves matter: a
// renumbering breaks every changelog entry and editor filter that cites the old
// one, and a collision is worse still, because two different mistakes would
// render as the same code and no message could tell a user which had happened.
func TestEveryCodeKeepsItsNumber(t *testing.T) {
	byNumber := make(map[string]string, len(wantCodeNumbers))
	for _, c := range wantCodeNumbers {
		if got := c.code.String(); got != c.want {
			t.Errorf("%s is %s, want %s; a code that has shipped keeps its number", c.name, got, c.want)
		}
		if prev, taken := byNumber[c.code.String()]; taken {
			t.Errorf("%s and %s are both %s; a number names one fact", prev, c.name, c.code)
		}
		byNumber[c.code.String()] = c.name
	}
}

// declaredCodes is every Code-typed constant codes.go declares, by name. It is
// what makes the two completeness tests below mean "every code" rather than
// "every code someone wrote in one particular way".
//
// It walks the file's syntax tree instead of matching text, because the text
// had one spelling and the language has many. The regex this replaces was
// `^\t(\w+) Code = \d+$`, and eleven declaration forms were measured against
// it: ten were missed, eight of them gofmt-stable. A trailing line comment. A
// hex literal. `iota` arithmetic. A grouped `X, Y Code = 1, 2`. A spec that
// inherits its type from the one above it. `X = Code(304)`. `X = TagOutOfRange`.
// A top-level `const` outside the block. CRLF line endings.
//
// On its own each miss fails the count check beside it -- but the count is
// restored by deleting the code's two oracle rows, and a demotion made in the
// same commit then passes gofmt, vet and every test in the repo. That is a
// code lifted clean out of the completeness guarantee, which is the one thing
// these tests exist to make impossible.
//
// go/ast and go/parser are standard library. go.mod has no third-party
// dependency and this does not give it one.
func declaredCodes(t *testing.T) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "codes.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}

	isCode := map[string]bool{}
	var names []string

	// `X = TagOutOfRange` takes its type from a constant declared elsewhere in
	// the file, possibly below it, so the walk repeats until it learns nothing
	// new rather than trusting declaration order.
	for {
		before := len(names)
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			// Within one const block a spec with no expression repeats the
			// type AND the expression of the spec above it, which is how the
			// iota form is written. carried is that repeated answer.
			carried := false
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				switch {
				case len(vs.Values) == 0:
					// repeats the spec above: carried already says what it is
				case vs.Type != nil:
					carried = isCodeIdent(vs.Type)
				default:
					carried = yieldsACode(vs.Values[0], isCode)
				}
				if !carried {
					continue
				}
				for _, n := range vs.Names {
					if n.Name != "_" && !isCode[n.Name] {
						isCode[n.Name] = true
						names = append(names, n.Name)
					}
				}
			}
		}
		if len(names) == before {
			return names
		}
	}
}

func isCodeIdent(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "Code"
}

// yieldsACode reports whether an untyped const expression is a Code anyway:
// a conversion `Code(304)`, a reference to a constant already known to be one,
// or either of those inside parentheses or arithmetic.
func yieldsACode(e ast.Expr, isCode map[string]bool) bool {
	switch e := e.(type) {
	case *ast.CallExpr:
		return isCodeIdent(e.Fun)
	case *ast.Ident:
		return isCode[e.Name]
	case *ast.ParenExpr:
		return yieldsACode(e.X, isCode)
	case *ast.BinaryExpr:
		return yieldsACode(e.X, isCode) || yieldsACode(e.Y, isCode)
	}
	return false
}

// The table above is only an oracle if it is complete, so the names -- and only
// the names -- are read back out of codes.go. A code added without a line here
// fails, which is the point at which someone has to decide what group it is in
// and what number is free in it. The numbers stay literals in the table; taking
// those from the source too would be the tautology this test exists to avoid.
func TestEveryCodeIsInTheTable(t *testing.T) {
	listed := make(map[string]bool, len(wantCodeNumbers))
	for _, c := range wantCodeNumbers {
		listed[c.name] = true
	}
	declared := declaredCodes(t)
	if len(declared) != len(wantCodeNumbers) {
		t.Errorf("codes.go declares %d codes, the table lists %d", len(declared), len(wantCodeNumbers))
	}
	for _, name := range declared {
		if !listed[name] {
			t.Errorf("%s is declared in codes.go and is in no test that says what number it has", name)
		}
	}
}

// Every code and the severity it carries. Severity is what a diagnostic DOES:
// an error is what HasErrors reports and what stops the driver before it hands
// a half-read file to a backend, so a code demoted to a warning is praguec
// accepting a schema it exists to reject. It used to be unpinnable -- the
// severity was an argument at each of the 56 call sites, chosen by which method
// name was typed, and nothing about a Code could be asked what it was.
//
// Every code is an error today. That is not a reason to leave the table out:
// the table is what makes a demotion a line of this file rather than a silent
// change of behaviour, and "all of them" is the claim being made.
var wantCodeSeverities = []struct {
	name string
	code Code
	want Severity
}{
	{"UnterminatedBlockComment", UnterminatedBlockComment, Error},
	{"UnterminatedString", UnterminatedString, Error},
	{"UnexpectedCharacter", UnexpectedCharacter, Error},
	{"IntegerOutOfRange", IntegerOutOfRange, Error},

	{"MissingRevision", MissingRevision, Error},
	{"RevisionNotFirst", RevisionNotFirst, Error},
	{"UnsupportedRevision", UnsupportedRevision, Error},
	{"DuplicateRevision", DuplicateRevision, Error},
	{"MissingNamespace", MissingNamespace, Error},
	{"DuplicateNamespace", DuplicateNamespace, Error},
	{"ImportNotInHeader", ImportNotInHeader, Error},
	{"ImportNotFound", ImportNotFound, Error},
	{"ImportAmbiguous", ImportAmbiguous, Error},
	{"ImportOutsidePublished", ImportOutsidePublished, Error},

	{"UnexpectedToken", UnexpectedToken, Error},
	{"UnknownDeclaration", UnknownDeclaration, Error},
	{"KeyNotAllowed", KeyNotAllowed, Error},
	{"ViewSourceMissing", ViewSourceMissing, Error},
	{"DuplicateDeclaration", DuplicateDeclaration, Error},
	{"ViewSourceNotFound", ViewSourceNotFound, Error},
	{"ViewSourceNotSelectable", ViewSourceNotSelectable, Error},
	{"BuiltinTypeDeclared", BuiltinTypeDeclared, Error},
	{"EnumBackingNotInteger", EnumBackingNotInteger, Error},
	{"EnumValueIsReserved", EnumValueIsReserved, Error},
	{"MalformedExtern", MalformedExtern, Error},
	{"ExternMisused", ExternMisused, Error},

	{"TagOutOfRange", TagOutOfRange, Error},
	{"PrecisionNotAllowed", PrecisionNotAllowed, Error},
	{"PrecisionRequired", PrecisionRequired, Error},
	{"DuplicateTag", DuplicateTag, Error},
	{"TagIsReserved", TagIsReserved, Error},
	{"ReservedRangeReversed", ReservedRangeReversed, Error},
	{"TypeArgumentCountWrong", TypeArgumentCountWrong, Error},
	{"TypeArgumentsNotAllowed", TypeArgumentsNotAllowed, Error},
	{"TagInViewMember", TagInViewMember, Error},
	{"ScalarInViewMember", ScalarInViewMember, Error},
	{"DuplicateMember", DuplicateMember, Error},
	{"UnknownType", UnknownType, Error},
	{"NoSuchMember", NoSuchMember, Error},
	{"NarrowingNotAView", NarrowingNotAView, Error},
	{"NarrowingSourceMismatch", NarrowingSourceMismatch, Error},
	{"AliasTargetNotFound", AliasTargetNotFound, Error},
	{"CompositeKeyPartNotFound", CompositeKeyPartNotFound, Error},
	{"RelationTargetNotFound", RelationTargetNotFound, Error},
	{"RelationTargetNotATable", RelationTargetNotATable, Error},
	{"EnrichmentOutsideTable", EnrichmentOutsideTable, Error},
	{"HeaderTypeUnsupported", HeaderTypeUnsupported, Error},
	{"TimestampTypeUnsupported", TimestampTypeUnsupported, Error},
	{"ConflictingEnrichment", ConflictingEnrichment, Error},
	{"FieldWithoutTag", FieldWithoutTag, Error},
	{"UnionOfNotAnEnum", UnionOfNotAnEnum, Error},
	{"NoSuchArm", NoSuchArm, Error},
	{"DuplicateArm", DuplicateArm, Error},
	{"RawOutsideUnion", RawOutsideUnion, Error},
	{"EnumMemberOutOfRange", EnumMemberOutOfRange, Error},
	{"KeepCaseSpellingNotKept", KeepCaseSpellingNotKept, Warning},
	{"UnionDiscriminantTooWide", UnionDiscriminantTooWide, Error},
	{"IndexOutsideView", IndexOutsideView, Error},
	{"DuplicateIndex", DuplicateIndex, Error},
	{"UniqueOutsideSource", UniqueOutsideSource, Error},
	{"IndexTypeUnsupported", IndexTypeUnsupported, Error},
	{"RelationTypeMismatch", RelationTypeMismatch, Error},
	{"RelationViewAmbiguous", RelationViewAmbiguous, Warning},
	{"IndexOnForeignKey", IndexOnForeignKey, Warning},
	{"IndexConflictsWithForeignKey", IndexConflictsWithForeignKey, Error},
	{"NamesOutsideEnum", NamesOutsideEnum, Error},
	{"ClientMemberNotFound", ClientMemberNotFound, Error},
	{"ClientMemberNotACache", ClientMemberNotACache, Error},
	{"ClientTopicTwice", ClientTopicTwice, Error},
	{"DuplicateClient", DuplicateClient, Error},
	{"ClientEmpty", ClientEmpty, Error},
	{"ClientMemberNoVerb", ClientMemberNoVerb, Error},
	{"ClientVerbTwice", ClientVerbTwice, Error},
	{"ClientCannotProduce", ClientCannotProduce, Error},
	{"ClientMemberTwice", ClientMemberTwice, Error},
	{"ClientTableReadTwice", ClientTableReadTwice, Error},
	{"ViewKeyPartMissing", ViewKeyPartMissing, Error},
	{"TableWithoutKey", TableWithoutKey, Error},
	{"ClientMemberNameClash", ClientMemberNameClash, Error},
	{"MalformedNames", MalformedNames, Error},
	{"MalformedDefault", MalformedDefault, Error},
	{"TopicOutsideTable", TopicOutsideTable, Error},

	{"AnnotationNotAllowed", AnnotationNotAllowed, Error},
	{"UnknownAnnotationPrefix", UnknownAnnotationPrefix, Error},
	{"UnknownAnnotation", UnknownAnnotation, Error},
	{"UnterminatedAnnotation", UnterminatedAnnotation, Error},
	{"MalformedRelation", MalformedRelation, Error},
	{"MalformedHeader", MalformedHeader, Error},
	{"MalformedFromTimestamp", MalformedFromTimestamp, Error},
	{"MalformedIndex", MalformedIndex, Error},
	{"MalformedDocComment", MalformedDocComment, Warning},
	{"OrphanDocComment", OrphanDocComment, Warning},
	{"InheritDocUnresolved", InheritDocUnresolved, Warning},
	{"MalformedTopic", MalformedTopic, Error},
	{"DeclarationRemoved", DeclarationRemoved, Error},
	{"DeclarationKindChanged", DeclarationKindChanged, Error},
	{"FieldRemoved", FieldRemoved, Error},
	{"FieldTypeChanged", FieldTypeChanged, Error},
	{"FieldPresenceWidened", FieldPresenceWidened, Error},
	{"FieldRenamed", FieldRenamed, Error},
	{"FieldTagChanged", FieldTagChanged, Error},
	{"ReservationRemoved", ReservationRemoved, Error},
	{"KeyChanged", KeyChanged, Error},
	{"EnumMemberRemoved", EnumMemberRemoved, Error},
	{"EnumMemberRenumbered", EnumMemberRenumbered, Error},
	{"EnumMemberRenamed", EnumMemberRenamed, Error},
	{"EnumBackingChanged", EnumBackingChanged, Error},
	{"UnionArmRemoved", UnionArmRemoved, Error},
	{"UnionArmTypeChanged", UnionArmTypeChanged, Error},
	{"UnionDiscriminantChanged", UnionDiscriminantChanged, Error},
	{"EnrichmentChanged", EnrichmentChanged, Error},
	{"TopicChanged", TopicChanged, Error},

	{"NotYetImplemented", NotYetImplemented, Error},
}

// A code keeps its severity the way it keeps its number, and for the same
// reason: both are what the code MEANS to whoever reads praguec's output, and
// neither is the business of the stage that happens to raise it.
//
// The collision check is the whole of what holds the table's CODE column, and
// it needs to be, because the want column cannot hold it. Over in the number
// table each row carries a literal -- "PRAGUEC0304" -- so pointing a row's code
// at the wrong constant is caught by the row itself. Here every row's
// answer is the same word, Error, so the want column carries no identity at
// all: swap a row's code for another code and the row still passes. Two edits
// then hide a demotion completely -- register TagIsReserved as a Warning in
// codes.go, and point its row at TagOutOfRange -- and praguec goes on to
// GENERATE C# for a field reusing a retired tag, printing a warning and
// exiting 0. Measured across the language, 29 of the 45 codes survived that.
//
// What kills all 29 is one map. TestEveryCodeIsInTheSeverityTable pins the
// table complete by NAME against codes.go, so 45 rows name 45 distinct codes;
// any row aliased to another row's constant necessarily makes some code value
// appear twice, and some other code value not appear at all. The completeness
// being pinned elsewhere is what makes counting duplicates sufficient here.
func TestEveryCodeKeepsItsSeverity(t *testing.T) {
	byCode := make(map[Code]string, len(wantCodeSeverities))
	for _, c := range wantCodeSeverities {
		if got := c.code.Severity(); got != c.want {
			t.Errorf("%s is a %s, want a %s", c.name, got, c.want)
		}
		if prev, taken := byCode[c.code]; taken {
			t.Errorf("the rows for %s and %s both hold %s, so one code in the language has no row saying whether it fails the compile", prev, c.name, c.code)
		}
		byCode[c.code] = c.name
	}
}

// Nothing in protop is advisory, said once about the whole language rather than
// once per code.
//
// This is the third place a severity is written down and the three are not one
// fact repeated. severities says what a code does; wantCodeSeverities is the
// oracle that pins each code by name; and this pins the SHAPE of the set. The
// first two can be edited together -- and a demotion made in both agrees with
// itself, passes TestEveryCodeKeepsItsSeverity, and passes every derived gate
// assertion in check, load and syntax, because those derive what they expect
// from this package and so follow a demotion wherever it goes. Measured across
// all 45 codes, such an edit went unnoticed for 29 of them. This is what
// notices.
//
// It reads the code column of the oracle and ignores its want column on
// purpose: the table is held complete by TestEveryCodeIsInTheSeverityTable, so
// iterating it is iterating the language, and the expectation here is a literal
// that no edit to either of the other two places can move.
//
// protop carries exactly one advisory diagnostic, and this test is where the
// set of them is argued rather than absorbed. `map` is not advisory -- the
// parser raises NotYetImplemented as an error, which is what stops the driver
// instead of handing a half-read file to a backend. The first advisory is
// KeepCaseSpellingNotKept: [keep_case] says a name the Go emission cannot
// carry verbatim, Go spells its default instead, the wire is right and the
// output compiles, and refusing the schema would make the annotation useless
// on the very names that need it. Printing and carrying on is the honest
// answer there; anything else would have to be argued for.
func TestTheAdvisoryCodesAreExactly(t *testing.T) {
	// The doc-comment warnings follow C#, whose format they are: there a
	// malformed or misplaced doc comment warns and the build goes on.
	advisory := map[string]bool{"KeepCaseSpellingNotKept": true, "MalformedDocComment": true, "OrphanDocComment": true, "RelationViewAmbiguous": true, "IndexOnForeignKey": true, "InheritDocUnresolved": true}
	for _, c := range wantCodeSeverities {
		got := c.code.Severity()
		if got == Error && advisory[c.name] {
			t.Errorf("%s is an error; it is protop's advisory set member and must warn", c.name)
		}
		if got != Error && !advisory[c.name] {
			t.Errorf("%s is a %s; protop's advisory set is keep_case's spelling warning and the doc-comment warnings, and a code that does not fail the compile is one praguec prints and then accepts the schema anyway", c.name, got)
		}
	}
}

// The table is only an oracle if it is complete, so the names are read back out
// of codes.go, exactly as TestEveryCodeIsInTheTable does for the numbers. A
// code added without a line here fails, which is the point at which someone has
// to say out loud whether the new diagnostic stops the build.
//
// The severities stay literals in the table. Reading them from the map in
// codes.go would ask the implementation whether it agrees with itself, and
// since an unlisted code takes the zero value it would agree about every code
// nobody has thought about.
func TestEveryCodeIsInTheSeverityTable(t *testing.T) {
	listed := make(map[string]bool, len(wantCodeSeverities))
	for _, c := range wantCodeSeverities {
		listed[c.name] = true
	}
	declared := declaredCodes(t)
	if len(declared) != len(wantCodeSeverities) {
		t.Errorf("codes.go declares %d codes, the severity table lists %d", len(declared), len(wantCodeSeverities))
	}
	for _, name := range declared {
		if !listed[name] {
			t.Errorf("%s is declared in codes.go and is in no test that says whether it fails the compile", name)
		}
	}
}

// Raise reads the severity off the code rather than holding one of its own,
// which is the whole of the change and is invisible while every code is an
// error: Raise could pass Error as a constant and the table above would agree
// with it about all 45. So one code is registered as a warning for the length
// of this test and the answer is read back through both raising paths.
//
// The registry being a map, and being in this package, is what makes that
// possible -- and is the reason the severity table lives in codes.go rather
// than in a switch inside Raise.
func TestRaiseTakesTheSeverityFromTheCode(t *testing.T) {
	severities[NotYetImplemented] = Warning
	t.Cleanup(func() { delete(severities, NotYetImplemented) })

	f := source.NewFile("x.prague", "revision 1;\n")
	var b Bag
	b.Raise(NotYetImplemented, source.SpanAt(0), "on the bag")
	b.In(f).Raise(NotYetImplemented, source.SpanAt(0), "on the sink")

	for _, d := range b.All() {
		if d.Severity != Warning {
			t.Errorf("%q raised as a %s; Raise is not reading the code's severity", d.Message, d.Severity)
		}
	}
	if b.HasErrors() {
		t.Error("a bag of warnings reports HasErrors")
	}
}

func TestCodeString(t *testing.T) {
	if got := UnterminatedBlockComment.String(); got != "PRAGUEC0001" {
		t.Errorf("got %q, want PRAGUEC0001", got)
	}
	if got := NotYetImplemented.String(); got != "PRAGUEC0900" {
		t.Errorf("got %q, want PRAGUEC0900", got)
	}
}

func TestRenderUnderlinesTheSpan(t *testing.T) {
	f := source.NewFile("prague.prague", "revision 1;\nstruct Venue {\n  int64 id = 0;\n}\n")
	var b Bag
	b.Raise(TagOutOfRange, source.Span{Start: 40, End: 41}, "field tag must be greater than 0")

	want := "prague.prague:3:14: error PRAGUEC0300: field tag must be greater than 0\n" +
		"  |\n" +
		"3 |   int64 id = 0;\n" +
		"  |              ^"
	if got := Render(f, b.All()[0]); got != want {
		t.Errorf("Render =\n%s\n\nwant\n%s", got, want)
	}
}

func TestRenderClampsAMultiLineSpanToItsFirstLine(t *testing.T) {
	f := source.NewFile("x.prague", "/* forever\nand ever\n")
	var b Bag
	b.Raise(UnterminatedBlockComment, source.Span{Start: 0, End: source.Pos(len(f.Text))}, "unterminated block comment")

	want := "x.prague:1:1: error PRAGUEC0001: unterminated block comment\n" +
		"  |\n" +
		"1 | /* forever\n" +
		"  | ^^^^^^^^^^"
	if got := Render(f, b.All()[0]); got != want {
		t.Errorf("Render =\n%s\n\nwant\n%s", got, want)
	}
}

func TestRenderOfAnEmptyLineIsTheHeadlineAlone(t *testing.T) {
	f := source.NewFile("x.prague", "")
	var b Bag
	b.Raise(MissingRevision, source.SpanAt(0), "a protop file must open with `revision 1;`")

	want := "x.prague:1:1: error PRAGUEC0100: a protop file must open with `revision 1;`"
	if got := Render(f, b.All()[0]); got != want {
		t.Errorf("Render = %q, want %q", got, want)
	}
}

// The severity is rendered, and a warning says so. No code in the language is
// a warning today -- `map` included: NotYetImplemented is an error, which is
// what makes Check bail on a file holding one -- so Severity.String could
// return "error" for both and every golden raised through Raise would still
// pass. The unexported add is how this test raises one anyway: the warning path
// has to keep working for the first code that wants it, and a path with no test
// on it is a path that is already broken and does not know. The word is the
// only thing in the line that tells a reader whether the build stopped, and a
// warning that prints as an error is a build someone goes looking for a reason
// to have failed.
func TestRenderSaysWhichSeverityItIs(t *testing.T) {
	f := source.NewFile("x.prague", "map<string, int64> m = 1;\n")
	var b Bag
	b.add(Warning, NotYetImplemented, source.Span{Start: 0, End: 3}, "`map` is not read yet")

	want := "x.prague:1:1: warning PRAGUEC0900: `map` is not read yet\n" +
		"  |\n" +
		"1 | map<string, int64> m = 1;\n" +
		"  | ^^^"
	if got := Render(f, b.All()[0]); got != want {
		t.Errorf("Render =\n%s\n\nwant\n%s", got, want)
	}
	if Warning.String() == Error.String() {
		t.Errorf("both severities render as %q", Error)
	}
}

// Diagnostics are collected, never thrown: a bag holds every one in the order
// it was raised, and severity is what decides whether the compile failed.
func TestBagCollects(t *testing.T) {
	var b Bag
	if b.HasErrors() || b.Len() != 0 {
		t.Fatalf("a fresh bag reports Len=%d HasErrors=%v", b.Len(), b.HasErrors())
	}
	b.add(Warning, NotYetImplemented, source.SpanAt(0), "first")
	if b.HasErrors() {
		t.Error("a warning must not fail the compile")
	}
	b.Raise(TagOutOfRange, source.SpanAt(1), "second")
	if !b.HasErrors() || b.Len() != 2 {
		t.Fatalf("Len=%d HasErrors=%v, want 2 and true", b.Len(), b.HasErrors())
	}
	if all := b.All(); all[0].Message != "first" || all[1].Message != "second" {
		t.Errorf("diagnostics out of order: %q, %q", all[0].Message, all[1].Message)
	}
}

// HasErrors looks at every diagnostic, not at one of them.
//
// TestBagCollects builds its bag warning-then-error and so pins one half: a
// HasErrors rewritten to read only the FIRST diagnostic fails there. The other
// half was unheld -- one rewritten to read only the LAST passed the whole
// suite, because no bag anywhere in it held an error followed by a warning.
//
// That is harmless while every code is an error and stops being harmless on
// exactly the day this severity axis was built for. Recovery means a bag
// collects several diagnostics per file and the driver fills one bag across
// all of them, so the first advisory code protop ships will land after an
// error constantly -- and a gate reading the last diagnostic would report a
// clean compile for a schema it had just printed an error about.
//
// The bag is built through the unexported add, which is why add is unexported
// and in-package rather than gone: no code in the language is a warning, so
// there is no way to raise one through the exported path and no way to write
// this test without it.
func TestHasErrorsFindsAnErrorAnywhereInTheBag(t *testing.T) {
	for _, tc := range []struct {
		name string
		sevs []Severity
		want bool
	}{
		{"nothing at all", nil, false},
		{"a warning alone", []Severity{Warning}, false},
		{"an error alone", []Severity{Error}, true},
		{"a warning then an error", []Severity{Warning, Error}, true},
		{"an error then a warning", []Severity{Error, Warning}, true},
		{"an error between warnings", []Severity{Warning, Error, Warning}, true},
		{"warnings only", []Severity{Warning, Warning, Warning}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b Bag
			for i, sev := range tc.sevs {
				b.add(sev, NotYetImplemented, source.SpanAt(source.Pos(i)), "%d", i)
			}
			if got := b.HasErrors(); got != tc.want {
				t.Errorf("HasErrors = %v over %v, want %v; the gate reads the whole bag", got, tc.sevs, tc.want)
			}
		})
	}
}

// A span is a pair of byte offsets and says nothing about which file it indexes
// into, so a stage that sees several files at once -- the checking stage is the
// first -- reports through a sink that stamps the file on. Render then prefers
// the diagnostic's own file over whatever the caller had to hand, which is what
// makes one bag over a whole program renderable at all.
func TestADiagnosticCanNameTheFileItsSpanIsIn(t *testing.T) {
	prague := source.NewFile("prague.prague", "revision 1;\n")
	consumer := source.NewFile("consumer.prague", "import \"nope.prague\";\n")

	var b Bag
	b.In(consumer).Raise(ImportNotFound, source.Span{Start: 7, End: 20}, "no file %q in the set", "nope.prague")

	got := Render(prague, b.All()[0])
	want := "consumer.prague:1:8: error PRAGUEC0107: no file \"nope.prague\" in the set\n" +
		"  |\n" +
		"1 | import \"nope.prague\";\n" +
		"  |        ^^^^^^^^^^^^^"
	if got != want {
		t.Errorf("Render =\n%s\n\nwant\n%s", got, want)
	}
	if b.All()[0].File != consumer {
		t.Error("the sink did not stamp its file on the diagnostic")
	}
}

// A stage that sees one file at a time leaves the file off, and the frontend is
// such a stage: the caller handed Parse a file and knows which one it got back.
func TestADiagnosticRaisedOnTheBagNamesNoFile(t *testing.T) {
	var b Bag
	b.Raise(TagOutOfRange, source.SpanAt(0), "field tag must be greater than 0")
	if b.All()[0].File != nil {
		t.Error("a diagnostic raised on the bag itself must not name a file")
	}
}

// The MSVS form is the one shape MSBuild's canonical error parser reads, and
// the literal below is what that parser expects, character for character.
//
// The authority is dotnet/msbuild, src/Shared/CanonicalError.cs, and its
// OriginCategoryCodeTextExpressionPattern: `Origin : Subcategory Category Code
// : Text`, in that order, with the location one of `(line)`, `(line,col)`,
// `(line,col,line,col)` or `(line,col-col)`. **The comma between line and
// column is load-bearing** -- the `(line-col)` in Microsoft's own documentation
// is a typo with no regex behind it, and a build that got it wrong would log
// praguec's errors as plain messages and pass.
//
// Nothing generates this literal and no flag can rewrite it. It is written out
// because the format is a contract with a program praguec does not own, and the
// only way to hold a contract like that is to write down the other side of it.
func TestRenderMSVSIsTheShapeMSBuildParses(t *testing.T) {
	f := source.NewFile("prague.prague", "revision 1;\nstruct S {\n  int64 id = 0;\n}\n")

	var b Bag
	b.Raise(TagOutOfRange, source.Span{Start: 36, End: 37}, "field tag must be greater than 0")

	got := RenderAs(MSVS, f, b.All()[0])
	want := "prague.prague(3,14): error PRAGUEC0300: field tag must be greater than 0"
	if got != want {
		t.Errorf("RenderAs(MSVS) = %q\nwant %q", got, want)
	}

	// The same diagnostic in the same place, in the default form, so that the
	// two are held apart by something other than which function was called.
	if gcc := RenderAs(GCC, f, b.All()[0]); !strings.HasPrefix(gcc, "prague.prague:3:14: error PRAGUEC0300: ") {
		t.Errorf("RenderAs(GCC) = %q, want the colon form", gcc)
	}
}

// A diagnostic about no particular file takes the tool name as its origin, with
// a space before the colon, which is the spelling CanonicalError accepts for a
// message about no particular place. praguec raises none today -- every
// diagnostic carries a span on purpose -- so this pins the spelling before the
// first one exists rather than after a build has silently swallowed it.
func TestRenderMSVSOfADiagnosticWithNoFile(t *testing.T) {
	var b Bag
	b.Raise(ImportNotFound, source.SpanAt(0), "no file named %q was found", "gone.prague")

	got := RenderAs(MSVS, nil, b.All()[0])
	want := `praguec : error PRAGUEC0107: no file named "gone.prague" was found`
	if got != want {
		t.Errorf("RenderAs(MSVS) = %q\nwant %q", got, want)
	}
}

// The caret form has no positionless spelling of its own -- there is no line to
// quote and no column to point at -- so it is the headline under the same
// origin. Asserted because the alternative, until now, was a nil dereference.
func TestRenderGCCOfADiagnosticWithNoFile(t *testing.T) {
	var b Bag
	b.Raise(ImportNotFound, source.SpanAt(0), "no file named %q was found", "gone.prague")

	got := Render(nil, b.All()[0])
	want := `praguec: error PRAGUEC0107: no file named "gone.prague" was found`
	if got != want {
		t.Errorf("Render = %q\nwant %q", got, want)
	}
}

// MSBuild's error parser is line-based, so a message that wrapped would have
// its tail read as an unrelated line of build output. praguec's messages are
// long enough for this not to be hypothetical.
func TestRenderMSVSFlattensAMultiLineMessage(t *testing.T) {
	f := source.NewFile("a.prague", "revision 1;\n")

	var b Bag
	b.Raise(UnknownType, source.SpanAt(0), "one\ntwo\r\nthree\rfour")

	got := RenderAs(MSVS, f, b.All()[0])
	want := "a.prague(1,1): error PRAGUEC0311: one two three four"
	if got != want {
		t.Errorf("RenderAs(MSVS) = %q\nwant %q", got, want)
	}
}

// A warning renders as a warning in both forms. MSBuild branches on the word:
// the same line with `error` fails a build that the `warning` spelling does not.
func TestRenderMSVSSaysWhichSeverityItIs(t *testing.T) {
	f := source.NewFile("a.prague", "revision 1;\n")

	var b Bag
	b.add(Warning, NotYetImplemented, source.SpanAt(0), "not yet")

	got := RenderAs(MSVS, f, b.All()[0])
	want := "a.prague(1,1): warning PRAGUEC0900: not yet"
	if got != want {
		t.Errorf("RenderAs(MSVS) = %q\nwant %q", got, want)
	}
}

// The MSVS renderer honours the file a diagnostic names, the way the GCC one
// does. Rendering a cross-file diagnostic against the wrong file is the bug
// Diagnostic.File exists to prevent, and it has to be prevented in both forms.
func TestRenderMSVSHonoursTheFileTheDiagnosticNames(t *testing.T) {
	prague := source.NewFile("prague.prague", "revision 1;\n")
	consumer := source.NewFile("consumer.prague", "import \"nope.prague\";\n")

	var b Bag
	b.In(consumer).Raise(ImportNotFound, source.Span{Start: 7, End: 20}, "no file %q in the set", "nope.prague")

	got := RenderAs(MSVS, prague, b.All()[0])
	want := "consumer.prague(1,8): error PRAGUEC0107: no file \"nope.prague\" in the set"
	if got != want {
		t.Errorf("RenderAs(MSVS) = %q\nwant %q", got, want)
	}
}

// The two names --error-format accepts, and the fact that it accepts no others.
// The strings are buf's, which is where a user's fingers come from.
func TestParseFormat(t *testing.T) {
	for _, tc := range []struct {
		name string
		want Format
		ok   bool
	}{
		{"gcc", GCC, true},
		{"msvs", MSVS, true},
		{"text", GCC, false},
		{"json", GCC, false},
		{"github-actions", GitHubActions, true},
		{"github", GCC, false},
		{"", GCC, false},
		{"GCC", GCC, false},
	} {
		got, ok := ParseFormat(tc.name)
		if got != tc.want || ok != tc.ok {
			t.Errorf("ParseFormat(%q) = %v, %v; want %v, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

// The spellings round-trip, because --error-format's value and the name in a
// message about an unknown one are the same word.
func TestFormatString(t *testing.T) {
	for _, name := range []string{"gcc", "msvs", "github-actions"} {
		f, ok := ParseFormat(name)
		if !ok {
			t.Fatalf("ParseFormat(%q) rejected a name it must accept", name)
		}
		if f.String() != name {
			t.Errorf("Format(%q).String() = %q", name, f.String())
		}
	}
}

// The default format is GCC. It is asserted against the zero value rather than
// against a constant, because what makes it the default is that it is what a
// Format nobody set renders as.
//
// It is provisional: docs/research/proto-to-messagepack-csharp.md:924 and :1292
// both say the MSVS form should be the default. That contradiction is
// praguedb/praguec#64, filed rather than resolved, and this
// test is the one thing a ruling for the MSVS form would have to come and
// change.
func TestTheDefaultFormatIsTerminalFirst(t *testing.T) {
	var zero Format
	if zero != GCC {
		t.Fatalf("the zero Format is %v, want gcc", zero)
	}
	f := source.NewFile("a.prague", "revision 1;\n")
	var b Bag
	b.Raise(UnknownType, source.SpanAt(0), "x")
	if RenderAs(zero, f, b.All()[0]) != Render(f, b.All()[0]) {
		t.Error("the zero Format does not render as the caret form")
	}
}

// A stage that reports one file at a time gets its file stamped by the driver
// that owns the several. Without this, a parse error in the fourth file of a
// compile renders its snippet against the first -- which is not a wrong
// position, it is a position in the wrong file, and it points at real source.
func TestWithinStampsTheFileOnWhatItAdds(t *testing.T) {
	first := source.NewFile("first.prague", "revision 1;\n")
	fourth := source.NewFile("fourth.prague", "revision 1;\n")

	var b Bag
	b.Raise(MissingNamespace, source.SpanAt(0), "before")
	b.Within(fourth, func(bag *Bag) {
		bag.Raise(MissingNamespace, source.SpanAt(0), "inside")
	})
	b.Raise(MissingNamespace, source.SpanAt(0), "after")

	got := []*source.File{b.All()[0].File, b.All()[1].File, b.All()[2].File}
	want := []*source.File{nil, fourth, nil}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("diagnostic %d names %v, want %v", i, got[i], want[i])
		}
	}
	if b.All()[1].File == first {
		t.Error("the wrong file was stamped")
	}
}

// Within stamps every diagnostic the stage added, not the first one.
//
// A stage that sees one file at a time is a parser, and a parser that finds one
// mistake finds several: recovery is what the frontend does instead of
// stopping. A stamp that reached only as far as the first would leave the rest
// rendering their snippets against whichever file the printer was handed --
// which is real source at a real position in the wrong file, the hardest kind
// of wrong output to disbelieve.
func TestWithinStampsEveryDiagnosticTheStageAdded(t *testing.T) {
	first := source.NewFile("first.prague", "revision 1;\n")
	fourth := source.NewFile("fourth.prague", "revision 1;\n")

	var b Bag
	b.Within(first, func(bag *Bag) {
		bag.Raise(MissingNamespace, source.SpanAt(0), "one")
	})
	b.Within(fourth, func(bag *Bag) {
		for _, msg := range []string{"one", "two", "three", "four"} {
			bag.Raise(MissingNamespace, source.SpanAt(0), "%s", msg)
		}
	})

	if b.Len() != 5 {
		t.Fatalf("%d diagnostics, want 5", b.Len())
	}
	for i, d := range b.All()[1:] {
		if d.File != fourth {
			t.Errorf("diagnostic %d of the second file names %v, want fourth.prague", i, d.File)
		}
	}
}

// Within does not overwrite a file a diagnostic already names. A stage that
// knows which file it is talking about -- the checker, reporting a view in one
// file against its source in another -- is more right than the driver is.
func TestWithinLeavesAnAlreadyNamedFileAlone(t *testing.T) {
	outer := source.NewFile("outer.prague", "revision 1;\n")
	inner := source.NewFile("inner.prague", "revision 1;\n")

	var b Bag
	b.Within(outer, func(bag *Bag) {
		bag.In(inner).Raise(ViewSourceNotFound, source.SpanAt(0), "elsewhere")
	})
	if b.All()[0].File != inner {
		t.Errorf("Within overwrote the file the stage named")
	}
}

// The GitHub form is a workflow command the runner turns into an annotation:
// the span becomes line, col, endLine and endColumn, and the message and
// properties carry the runner's escapes.
func TestRenderGitHubActionsIsAWorkflowCommand(t *testing.T) {
	f := source.NewFile("dir,x/a.prague", "revision 1;\nstruct S { int64 a = 0; }\n")
	var b Bag
	b.Raise(TagOutOfRange, source.Span{Start: 33, End: 34}, "tag 0: 100%% wrong\nsee spec")
	got := RenderAs(GitHubActions, f, b.All()[0])
	want := "::error file=dir%2Cx/a.prague,line=2,col=22,endLine=2,endColumn=23,title=PRAGUEC" + fmt.Sprintf("%04d", int(TagOutOfRange)) + "::tag 0: 100%25 wrong%0Asee spec"
	if got != want {
		t.Errorf("RenderAs(GitHubActions) =\n%q\nwant\n%q", got, want)
	}
}
