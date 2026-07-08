package usecases_test

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
)

func releaseNodeWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"web/package.json":  &fstest.MapFile{Data: []byte("{\n  \"name\": \"@org/web\",\n  \"version\": \"1.0.0\"\n}\n")},
		"web/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
	}
}

type effectsRecorder struct {
	writes    map[string]string
	tags      []string
	committed bool
	pushed    bool
}

func (r *effectsRecorder) effects() usecases.ReleaseEffects {
	return usecases.ReleaseEffects{
		WriteFile: func(path, content string) error { r.writes[path] = content; return nil },
		TagExists: func(string) (bool, error) { return false, nil },
		CreateTag: func(name, _ string) error { r.tags = append(r.tags, name); return nil },
		Commit:    func(string, []string) error { r.committed = true; return nil },
		Push:      func() error { r.pushed = true; return nil },
	}
}

// TestReleasePlanBumpsWritesAndTags checks that a write release bumps the version,
// writes the config, native manifest, and changelog, and creates the tag.
func TestReleasePlanBumpsWritesAndTags(t *testing.T) {
	source := commitSourceStub{
		commits: fixedCommits(version.Commit{Subject: "feat: add endpoint", Files: []string{"web/index.js"}}),
	}.source()
	rec := &effectsRecorder{writes: map[string]string{}}

	result, err := usecases.Release(releaseNodeWorkspace(), "main", false, true, false, rec.effects(), source)
	if err != nil {
		t.Fatalf("Release: %v", err)
	}

	for _, f := range []string{"web/utilitas.yaml", "web/package.json", "web/CHANGELOG.md"} {
		if _, ok := rec.writes[f]; !ok {
			t.Errorf("release did not write %s; writes=%v", f, rec.writes)
		}
	}
	if !slices.Contains(rec.tags, "@org/web@1.1.0") {
		t.Errorf("tags = %v, want it to include @org/web@1.1.0", rec.tags)
	}
	if !rec.committed {
		t.Error("release did not commit")
	}
	if len(result.Entries) != 1 {
		t.Errorf("result entries = %d, want 1", len(result.Entries))
	}
}
