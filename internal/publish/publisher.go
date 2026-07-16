package publish

import "github.com/ekkert/utilitas/internal/project"

// Publisher publishes a project to its ecosystem registry. It is an outbound
// port: the domain names it, an adapter implements it, one adapter per ecosystem.
// version is the version being published, which Plan has reconciled with the
// project's manifest; it is empty for a dynamic version the build resolves. Publish
// returns the version actually published, which the adapter reads back from what it
// built or uploaded.
type Publisher interface {
	Publish(p project.Project, version string) (string, error)
}
