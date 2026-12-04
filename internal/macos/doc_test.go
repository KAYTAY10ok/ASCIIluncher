package macos

import (
	"testing"
	"time"
)

func TestParseRunning(t *testing.T) {
	in := "123\tcom.microsoft.VSCode\tCode\t0.250\t/Applications/Visual Studio Code.app\n" +
		"9\t\tSomething\t-1.000\t\n" +
		"garbage line\n"
	got := parseRunning(in)
	if len(got) != 2 {
		t.Fatalf("got %d apps", len(got))
	}
	if got[0].PID != 123 || got[0].BundleID != "com.microsoft.VSCode" || got[0].Path != "/Applications/Visual Studio Code.app" || got[0].Age != 250*time.Millisecond {
		t.Fatalf("bad first app: %+v", got[0])
	}
	if got[1].Age != -1 || got[1].BundleID != "" {
		t.Fatalf("bad second app: %+v", got[1])
	}
}
