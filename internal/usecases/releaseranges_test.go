package usecases_test

import (
	"errors"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
)

// lockstepWorkspace declares lockstep versioning at the root and two Go projects
// at different current versions.
func lockstepWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"utilitas.yaml":       &fstest.MapFile{Data: []byte("versioning: lockstep\n")},
		"alpha/go.mod":        &fstest.MapFile{Data: []byte("module example.com/alpha\n")},
		"alpha/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 2.0.0\n")},
		"beta/go.mod":         &fstest.MapFile{Data: []byte("module example.com/beta\n")},
		"beta/utilitas.yaml":  &fstest.MapFile{Data: []byte("version: 1.5.0\n")},
	}
}

// twoProjectWorkspace declares two Go projects in the default independent mode.
func twoProjectWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"alpha/go.mod":        &fstest.MapFile{Data: []byte("module example.com/alpha\n")},
		"alpha/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
		"beta/go.mod":         &fstest.MapFile{Data: []byte("module example.com/beta\n")},
		"beta/utilitas.yaml":  &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
	}
}

// TestPlanVersionsLockstepBumpsEveryProjectToTheSharedVersion checks that lockstep
// mode bumps every project together to one shared version computed from the
// highest current version, even a project no commit touched.
func TestPlanVersionsLockstepBumpsEveryProjectToTheSharedVersion(t *testing.T) {
	source := commitSourceStub{
		commits: fixedCommits(version.Commit{Subject: "feat: alpha feature", Files: []string{"alpha/feature.go"}}),
	}.source()

	entries, err := usecases.PlanVersions(lockstepWorkspace(), "", false, source)
	require.NoError(t, err)
	require.Len(t, entries, 2, "lockstep should plan both projects")
	for _, e := range entries {
		assert.Equalf(t, "2.1.0", e.Next, "%s Next should be the shared 2.1.0", e.Project.Name)
	}
}

// TestPlanVersionsLockstepWithBaseSkipsTheTagLookup checks that an explicit base
// resolves the range without consulting the most-recent-tag lookup, so no git
// process runs to look up a tag the base would discard.
func TestPlanVersionsLockstepWithBaseSkipsTheTagLookup(t *testing.T) {
	tagCalls := 0
	source := commitSourceStub{
		commits:       fixedCommits(version.Commit{Subject: "feat: alpha feature", Files: []string{"alpha/feature.go"}}),
		mostRecentTag: func() (string, bool, error) { tagCalls++; return "example.com/alpha@2.0.0", true, nil },
	}.source()

	_, err := usecases.PlanVersions(lockstepWorkspace(), "develop", false, source)
	require.NoError(t, err)
	assert.Zero(t, tagCalls, "MostRecentTag should not be called when base is explicit")
}

// TestPlanVersionsLockstepWithoutTagRangesFromFullHistory checks that a lockstep
// release with no base and no tag ranges from the empty ref, the full history.
func TestPlanVersionsLockstepWithoutTagRangesFromFullHistory(t *testing.T) {
	gotRef := "unset"
	source := commitSourceStub{
		commits: func(ref string) ([]version.Commit, error) {
			gotRef = ref
			return nil, nil
		},
	}.source()

	_, err := usecases.PlanVersions(lockstepWorkspace(), "", false, source)
	require.NoError(t, err)
	assert.Empty(t, gotRef, "range ref should be empty for the full history when there is no tag")
}

// TestPlanVersionsIndependentRangesEachProjectFromItsOwnTag checks that the
// default independent mode ranges each project from its own last tag: alpha saw a
// feat after its tag, beta's range is empty, so only alpha is released.
func TestPlanVersionsIndependentRangesEachProjectFromItsOwnTag(t *testing.T) {
	source := commitSourceStub{
		mostRecentProjectTag: func(name string) (string, bool, error) { return name + "@1.0.0", true, nil },
		commits: func(ref string) ([]version.Commit, error) {
			if ref == "example.com/alpha@1.0.0" {
				return []version.Commit{{Subject: "feat: alpha feature", Files: []string{"alpha/feature.go"}}}, nil
			}
			return nil, nil
		},
	}.source()

	entries, err := usecases.PlanVersions(twoProjectWorkspace(), "", false, source)
	require.NoError(t, err)
	require.Len(t, entries, 1, "only alpha should be released")
	assert.Equal(t, "example.com/alpha", entries[0].Project.Name)
	assert.Equal(t, "1.1.0", entries[0].Next)
}

// TestPlanVersionsIndependentRangesFromFullHistoryWithoutTag checks that a project
// with no tag ranges from the empty ref, the full history.
func TestPlanVersionsIndependentRangesFromFullHistoryWithoutTag(t *testing.T) {
	seen := map[string]bool{}
	source := commitSourceStub{
		mostRecentProjectTag: func(string) (string, bool, error) { return "", false, nil },
		commits: func(ref string) ([]version.Commit, error) {
			seen[ref] = true
			return nil, nil
		},
	}.source()

	_, err := usecases.PlanVersions(twoProjectWorkspace(), "", false, source)
	require.NoError(t, err)
	assert.True(t, seen[""], "a project with no tag should range from the empty ref")
}

// TestPlanVersionsPropagatesTagLookupError checks that an error resolving a
// project's baseline tag surfaces from the use case.
func TestPlanVersionsPropagatesTagLookupError(t *testing.T) {
	wantErr := errors.New("git rev-list failed")
	source := commitSourceStub{
		mostRecentProjectTag: func(string) (string, bool, error) { return "", false, wantErr },
	}.source()

	_, err := usecases.PlanVersions(twoProjectWorkspace(), "", false, source)
	assert.ErrorIs(t, err, wantErr, "error should carry the tag lookup failure")
}
