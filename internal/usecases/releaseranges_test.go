package usecases_test

import (
	"errors"
	"testing"
	"testing/fstest"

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
	if err != nil {
		t.Fatalf("PlanVersions: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %d, want 2 in lockstep", len(entries))
	}
	for _, e := range entries {
		if e.Next != "2.1.0" {
			t.Errorf("%s Next = %q, want the shared 2.1.0", e.Project.Name, e.Next)
		}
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

	if _, err := usecases.PlanVersions(lockstepWorkspace(), "develop", false, source); err != nil {
		t.Fatalf("PlanVersions: %v", err)
	}
	if tagCalls != 0 {
		t.Errorf("MostRecentTag called %d times, want 0 when base is explicit", tagCalls)
	}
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

	if _, err := usecases.PlanVersions(lockstepWorkspace(), "", false, source); err != nil {
		t.Fatalf("PlanVersions: %v", err)
	}
	if gotRef != "" {
		t.Errorf("range ref = %q, want empty for the full history when there is no tag", gotRef)
	}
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
	if err != nil {
		t.Fatalf("PlanVersions: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want only alpha released", len(entries))
	}
	if entries[0].Project.Name != "example.com/alpha" || entries[0].Next != "1.1.0" {
		t.Errorf("entry = %s -> %s, want example.com/alpha -> 1.1.0", entries[0].Project.Name, entries[0].Next)
	}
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

	if _, err := usecases.PlanVersions(twoProjectWorkspace(), "", false, source); err != nil {
		t.Fatalf("PlanVersions: %v", err)
	}
	if !seen[""] {
		t.Errorf("want a project with no tag to range from the empty ref; refs seen = %v", seen)
	}
}

// TestPlanVersionsPropagatesTagLookupError checks that an error resolving a
// project's baseline tag surfaces from the use case.
func TestPlanVersionsPropagatesTagLookupError(t *testing.T) {
	wantErr := errors.New("git rev-list failed")
	source := commitSourceStub{
		mostRecentProjectTag: func(string) (string, bool, error) { return "", false, wantErr },
	}.source()

	_, err := usecases.PlanVersions(twoProjectWorkspace(), "", false, source)
	if !errors.Is(err, wantErr) {
		t.Errorf("err = %v, want it to carry %v", err, wantErr)
	}
}
