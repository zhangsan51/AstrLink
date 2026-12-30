package console

import (
	"testing"

	"github.com/QuantumNous/astrlink/core/agentskills"
)

func TestAgentSkillsDownload(t *testing.T) {
	fixture := newFixture(t, testPassword)
	c := fixture.console
	if dl := (call{method: "GET", path: agentskills.DownloadPath}).do(c); dl.Code != 200 || dl.Header().Get("Content-Type") != "application/zip" {
		t.Fatal("missing portable skill download")
	}
}
