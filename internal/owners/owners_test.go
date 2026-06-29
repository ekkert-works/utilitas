package owners_test

import (
	"reflect"
	"testing"

	"github.com/ekkert/utilitas/internal/owners"
)

func TestParseOrdersRulesAndSkipsCommentsAndBlanks(t *testing.T) {
	content := `
# ownership rules
*        @org/default

/docs/   @org/docs-team
*.go     @org/go-team @alice
`

	rules := owners.Parse(content)

	want := []owners.Rule{
		{Pattern: "*", Owners: []string{"@org/default"}},
		{Pattern: "/docs/", Owners: []string{"@org/docs-team"}},
		{Pattern: "*.go", Owners: []string{"@org/go-team", "@alice"}},
	}
	if !reflect.DeepEqual(rules, want) {
		t.Errorf("Parse = %#v, want %#v", rules, want)
	}
}
