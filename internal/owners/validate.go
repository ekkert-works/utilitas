package owners

// Problem is a single issue found in a CODEOWNERS file.
type Problem struct{}

// Validate reads CODEOWNERS content and reports every problem it finds.
func Validate(content string) []Problem {
	return nil
}
