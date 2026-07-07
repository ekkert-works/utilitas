package project_test

import (
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/project"
)

func TestDiscoversGoProjectFromGoMod(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod": &fstest.MapFile{
			Data: []byte("module github.com/org/repo/services/api\n\ngo 1.26\n"),
		},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "github.com/org/repo/services/api", Language: project.Go, Root: "services/api", ManifestName: "github.com/org/repo/services/api"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestDiscoversMavenProjectFromPom(t *testing.T) {
	pom := `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <groupId>com.example</groupId>
  <artifactId>api</artifactId>
  <version>1.0.0</version>
</project>
`
	fsys := fstest.MapFS{
		"services/api/pom.xml": &fstest.MapFile{Data: []byte(pom)},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "com.example:api", Language: project.Maven, Root: "services/api", ManifestName: "com.example:api"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestMavenModuleInheritsGroupIDFromParent(t *testing.T) {
	pom := `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <parent>
    <groupId>com.example</groupId>
    <artifactId>parent</artifactId>
    <version>1.0.0</version>
  </parent>
  <artifactId>core</artifactId>
</project>
`
	fsys := fstest.MapFS{
		"core/pom.xml": &fstest.MapFile{Data: []byte(pom)},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "com.example:core", Language: project.Maven, Root: "core", ManifestName: "com.example:core"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestMavenDependenciesAreGroupIDArtifactID(t *testing.T) {
	app := `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <groupId>com.example</groupId>
  <artifactId>app</artifactId>
  <version>1.0.0</version>
  <dependencies>
    <dependency>
      <groupId>com.example</groupId>
      <artifactId>lib</artifactId>
      <version>1.0.0</version>
    </dependency>
    <dependency>
      <groupId>org.apache.commons</groupId>
      <artifactId>commons-lang3</artifactId>
      <version>3.12.0</version>
    </dependency>
  </dependencies>
</project>
`
	lib := `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <groupId>com.example</groupId>
  <artifactId>lib</artifactId>
  <version>1.0.0</version>
</project>
`
	fsys := fstest.MapFS{
		"app/pom.xml": &fstest.MapFile{Data: []byte(app)},
		"lib/pom.xml": &fstest.MapFile{Data: []byte(lib)},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "com.example:app", Language: project.Maven, Root: "app", ManifestName: "com.example:app", ManifestDeps: []string{"com.example:lib", "org.apache.commons:commons-lang3"}},
		{Name: "com.example:lib", Language: project.Maven, Root: "lib", ManifestName: "com.example:lib"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestDiscoversGradleProjectFromBuildGradle(t *testing.T) {
	build := `plugins {
    id 'java'
}
`
	fsys := fstest.MapFS{
		"services/api/build.gradle": &fstest.MapFile{Data: []byte(build)},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "api", Language: project.Gradle, Root: "services/api", ManifestName: "api"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestDiscoversGradleProjectFromBuildGradleKts(t *testing.T) {
	build := `plugins {
    kotlin("jvm")
}
`
	fsys := fstest.MapFS{
		"services/api/build.gradle.kts": &fstest.MapFile{Data: []byte(build)},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "api", Language: project.Gradle, Root: "services/api", ManifestName: "api"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestGradleProjectReferencesBecomeDependencies(t *testing.T) {
	groovyApp := `dependencies {
    implementation project(':lib')
    testImplementation project(':lib')
}
`
	kotlinWeb := `dependencies {
    implementation(project(":lib"))
}
`
	fsys := fstest.MapFS{
		"app/build.gradle":     &fstest.MapFile{Data: []byte(groovyApp)},
		"lib/build.gradle":     &fstest.MapFile{Data: []byte("")},
		"web/build.gradle.kts": &fstest.MapFile{Data: []byte(kotlinWeb)},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "app", Language: project.Gradle, Root: "app", ManifestName: "app", ManifestDeps: []string{"lib"}},
		{Name: "lib", Language: project.Gradle, Root: "lib", ManifestName: "lib"},
		{Name: "web", Language: project.Gradle, Root: "web", ManifestName: "web", ManifestDeps: []string{"lib"}},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestSettingsGradleMapsNestedModuleToItsPath(t *testing.T) {
	settings := `rootProject.name = 'demo'
include ':app', ':libs:util'
`
	app := `dependencies {
    implementation project(':libs:util')
}
`
	fsys := fstest.MapFS{
		"settings.gradle":        &fstest.MapFile{Data: []byte(settings)},
		"app/build.gradle":       &fstest.MapFile{Data: []byte(app)},
		"libs/util/build.gradle": &fstest.MapFile{Data: []byte("")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "app", Language: project.Gradle, Root: "app", ManifestName: "app", ManifestDeps: []string{"libs:util"}},
		{Name: "libs:util", Language: project.Gradle, Root: "libs/util", ManifestName: "libs:util"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestSettingsGradleRootProjectNameNamesTheRoot(t *testing.T) {
	settings := `rootProject.name = 'my-application'
`
	fsys := fstest.MapFS{
		"myapp/settings.gradle": &fstest.MapFile{Data: []byte(settings)},
		"myapp/build.gradle":    &fstest.MapFile{Data: []byte("")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "my-application", Language: project.Gradle, Root: "myapp", ManifestName: "my-application"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestSettingsGradleKtsParsedEquivalently(t *testing.T) {
	settings := `rootProject.name = "demo"
include(":app", ":libs:util")
`
	app := `dependencies {
    implementation(project(":libs:util"))
}
`
	fsys := fstest.MapFS{
		"myapp/settings.gradle.kts":        &fstest.MapFile{Data: []byte(settings)},
		"myapp/build.gradle.kts":           &fstest.MapFile{Data: []byte("")},
		"myapp/app/build.gradle.kts":       &fstest.MapFile{Data: []byte(app)},
		"myapp/libs/util/build.gradle.kts": &fstest.MapFile{Data: []byte("")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "demo", Language: project.Gradle, Root: "myapp", ManifestName: "demo"},
		{Name: "app", Language: project.Gradle, Root: "myapp/app", ManifestName: "app", ManifestDeps: []string{"libs:util"}},
		{Name: "libs:util", Language: project.Gradle, Root: "myapp/libs/util", ManifestName: "libs:util"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestConfigOverridesNameAndAddsFields(t *testing.T) {
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module github.com/org/repo/services/api\n")},
		"services/api/utilitas.yaml": &fstest.MapFile{Data: []byte("name: api\nversion: 1.2.0\n")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "api", Language: project.Go, Root: "services/api", Version: "1.2.0", ManifestName: "github.com/org/repo/services/api", Configured: true},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestIgnoresDirectoriesWithoutManifest(t *testing.T) {
	fsys := fstest.MapFS{
		"docs/readme.md":   &fstest.MapFile{Data: []byte("# docs\n")},
		"scripts/build.sh": &fstest.MapFile{Data: []byte("echo build\n")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("Discover() = %#v, want no projects", projects)
	}
}

func TestDiscoverSkipsGitignoredDirectories(t *testing.T) {
	fsys := fstest.MapFS{
		".gitignore":                        &fstest.MapFile{Data: []byte("node_modules/\n")},
		"web/package.json":                  &fstest.MapFile{Data: []byte(`{"name": "@org/web"}`)},
		"web/node_modules/dep/package.json": &fstest.MapFile{Data: []byte(`{"name": "dep"}`)},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "@org/web", Language: project.Node, Root: "web", ManifestName: "@org/web"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestDiscoverHonorsNestedGitignore(t *testing.T) {
	fsys := fstest.MapFS{
		"web/.gitignore":              &fstest.MapFile{Data: []byte("vendor/\n")},
		"web/package.json":            &fstest.MapFile{Data: []byte(`{"name": "web"}`)},
		"web/vendor/dep/package.json": &fstest.MapFile{Data: []byte(`{"name": "vendor-dep"}`)},
		"vendor/pkg/package.json":     &fstest.MapFile{Data: []byte(`{"name": "root-vendor"}`)},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	// web/.gitignore prunes web/vendor only; the root vendor is untouched.
	want := []project.Project{
		{Name: "root-vendor", Language: project.Node, Root: "vendor/pkg", ManifestName: "root-vendor"},
		{Name: "web", Language: project.Node, Root: "web", ManifestName: "web"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestNestedGitignorePatternsAreRelativeToTheirDirectory(t *testing.T) {
	fsys := fstest.MapFS{
		"app/.gitignore":             &fstest.MapFile{Data: []byte("/build\n")},
		"app/package.json":           &fstest.MapFile{Data: []byte(`{"name": "app"}`)},
		"app/build/package.json":     &fstest.MapFile{Data: []byte(`{"name": "app-build"}`)},
		"app/sub/build/package.json": &fstest.MapFile{Data: []byte(`{"name": "sub-build"}`)},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	// /build is anchored to app, so app/build is pruned but app/sub/build is not.
	want := []project.Project{
		{Name: "app", Language: project.Node, Root: "app", ManifestName: "app"},
		{Name: "sub-build", Language: project.Node, Root: "app/sub/build", ManifestName: "sub-build"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestNegationReincludesASibling(t *testing.T) {
	fsys := fstest.MapFS{
		".gitignore":              &fstest.MapFile{Data: []byte("cache-*/\n!cache-keep/\n")},
		"cache-drop/package.json": &fstest.MapFile{Data: []byte(`{"name": "drop"}`)},
		"cache-keep/package.json": &fstest.MapFile{Data: []byte(`{"name": "keep"}`)},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	want := []project.Project{
		{Name: "keep", Language: project.Node, Root: "cache-keep", ManifestName: "keep"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestNestedGitignoreNegatesAParentRule(t *testing.T) {
	fsys := fstest.MapFS{
		".gitignore":              &fstest.MapFile{Data: []byte("vendor/\n")},
		"app/.gitignore":          &fstest.MapFile{Data: []byte("!vendor/\n")},
		"app/vendor/package.json": &fstest.MapFile{Data: []byte(`{"name": "app-vendor"}`)},
		"lib/vendor/package.json": &fstest.MapFile{Data: []byte(`{"name": "lib-vendor"}`)},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	// The root ignores vendor everywhere; app/.gitignore re-includes it under app.
	want := []project.Project{
		{Name: "app-vendor", Language: project.Node, Root: "app/vendor", ManifestName: "app-vendor"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}

func TestDiscoversProjectsAcrossLanguages(t *testing.T) {
	pom := `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <groupId>com.example</groupId>
  <artifactId>core</artifactId>
  <version>1.0.0</version>
</project>
`
	fsys := fstest.MapFS{
		"services/api/go.mod":        &fstest.MapFile{Data: []byte("module github.com/org/repo/services/api\n")},
		"web/package.json":           &fstest.MapFile{Data: []byte(`{"name": "@org/web", "version": "1.0.0"}`)},
		"jobs/worker/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"worker\"\nversion = \"0.1.0\"\n")},
		"libs/core/pom.xml":          &fstest.MapFile{Data: []byte(pom)},
		"apps/gateway/build.gradle":  &fstest.MapFile{Data: []byte("plugins { id 'java' }\n")},
	}

	projects, err := project.Discover(fsys)
	if err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	// fs.WalkDir visits paths in lexical order: apps, jobs, libs, services, web.
	want := []project.Project{
		{Name: "gateway", Language: project.Gradle, Root: "apps/gateway", ManifestName: "gateway"},
		{Name: "worker", Language: project.Python, Root: "jobs/worker", ManifestName: "worker"},
		{Name: "com.example:core", Language: project.Maven, Root: "libs/core", ManifestName: "com.example:core"},
		{Name: "github.com/org/repo/services/api", Language: project.Go, Root: "services/api", ManifestName: "github.com/org/repo/services/api"},
		{Name: "@org/web", Language: project.Node, Root: "web", ManifestName: "@org/web"},
	}
	if !reflect.DeepEqual(projects, want) {
		t.Errorf("Discover() = %#v, want %#v", projects, want)
	}
}
