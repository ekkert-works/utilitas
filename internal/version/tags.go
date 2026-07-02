package version

// Tag is a git tag to create for a released project.
type Tag struct {
	Name    string
	Message string
}

// Tags computes the git tag to create for each released project in the plan.
func Tags(entries []PlanEntry) []Tag {
	tags := make([]Tag, 0, len(entries))
	for _, e := range entries {
		tags = append(tags, Tag{
			Name:    e.Project.Name + "@" + e.Next,
			Message: "Release " + e.Project.Name + " " + e.Next,
		})
	}
	return tags
}
