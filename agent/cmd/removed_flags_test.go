package cmd

import "testing"

func TestRemovedHermesFlagsFromOldUnitsStillParse(t *testing.T) {
	args := []string{"--hermes-ai-spool", "/var/lib/komari-agent-hermes/spool", "--enable-hermes-ai=false"}
	if err := RootCmd.PersistentFlags().Parse(args); err != nil {
		t.Fatalf("v1.0.62 unit arguments must keep parsing: %v", err)
	}
}
