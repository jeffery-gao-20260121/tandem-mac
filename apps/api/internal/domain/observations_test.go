package domain

import "testing"

func TestTraceMatchesTheLangfuseSeed(t *testing.T) {
	if got := Trace("session-simple", 1); got != "8086b27159610511694fa5cc3a2c249f" {
		t.Fatalf("trace = %s", got)
	}
}
