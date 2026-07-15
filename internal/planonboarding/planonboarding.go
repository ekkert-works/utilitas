// Package planonboarding plans the setup that brings a workspace up to utilitas
// conventions.
package planonboarding

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/onboarding"
	"github.com/ekkert/utilitas/internal/project"
)

// OnboardingPlan is what onboarding a workspace involves: the setup actions to
// apply and the example commands to show once it is set up.
type OnboardingPlan struct {
	Actions  []onboarding.Action
	Examples []string
}

// PlanOnboarding discovers the workspace's projects and plans its setup: the
// actions that bring it up to utilitas conventions and the example commands to
// try afterwards.
func PlanOnboarding(fsys fs.FS) (OnboardingPlan, error) {
	projects, err := project.Discover(fsys)
	if err != nil {
		return OnboardingPlan{}, err
	}
	actions, err := onboarding.Plan(fsys, projects)
	if err != nil {
		return OnboardingPlan{}, err
	}
	return OnboardingPlan{Actions: actions, Examples: onboarding.Examples(projects)}, nil
}
