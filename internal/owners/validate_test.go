package owners_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ekkert/utilitas/internal/owners"
)

func TestValidateAcceptsWellFormedCodeowners(t *testing.T) {
	content := `
# ownership rules
*        @org/default
/docs/   @org/docs-team
*.go     @org/go-team @alice
`

	problems := owners.Validate(content)

	assert.Empty(t, problems)
}
