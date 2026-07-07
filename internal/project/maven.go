package project

import "encoding/xml"

// mavenEcosystem discovers Maven projects from pom.xml.
type mavenEcosystem struct{ contentIdentity }

func (mavenEcosystem) manifests() []string { return []string{"pom.xml"} }

func (mavenEcosystem) language() Language { return Maven }

// parse extracts the groupId:artifactId identity and dependencies from a Maven
// pom.xml. A module that omits its own groupId inherits it from its <parent>, the
// standard multi-module layout. Dependencies come from the direct <dependencies>
// block only, so a parent pom's <dependencyManagement> entries are not treated as
// edges.
func (mavenEcosystem) parse(content []byte) (manifestInfo, bool, error) {
	var manifest struct {
		GroupID    string `xml:"groupId"`
		ArtifactID string `xml:"artifactId"`
		Parent     struct {
			GroupID string `xml:"groupId"`
		} `xml:"parent"`
		Dependencies []struct {
			GroupID    string `xml:"groupId"`
			ArtifactID string `xml:"artifactId"`
		} `xml:"dependencies>dependency"`
	}
	if err := xml.Unmarshal(content, &manifest); err != nil {
		return manifestInfo{}, false, err
	}
	if manifest.ArtifactID == "" {
		return manifestInfo{}, false, nil
	}
	groupID := manifest.GroupID
	if groupID == "" {
		groupID = manifest.Parent.GroupID
	}

	var deps []string
	for _, dep := range manifest.Dependencies {
		if dep.ArtifactID == "" {
			continue
		}
		deps = append(deps, dep.GroupID+":"+dep.ArtifactID)
	}
	return manifestInfo{name: groupID + ":" + manifest.ArtifactID, deps: deps}, true, nil
}
