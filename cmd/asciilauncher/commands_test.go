package main

import (
	"reflect"
	"testing"
)

func TestParseOpen(t *testing.T) {
	o, err := parseOpen([]string{"--exe", `C:\Program Files\x\brave.exe`, "--args64", "LS1h", "--", "--new-window", "x"})
	if err != nil || o.exe != `C:\Program Files\x\brave.exe` || o.args64 != "LS1h" || !reflect.DeepEqual(o.extra, []string{"--new-window", "x"}) {
		t.Fatalf("got %+v %v", o, err)
	}
	// "--" stripped by PowerShell: app arguments still go through
	o, _ = parseOpen([]string{"--cmd", "code", "--new-window", "."})
	if o.cmd != "code" || !reflect.DeepEqual(o.extra, []string{"--new-window", "."}) {
		t.Fatalf("got %+v", o)
	}
	o, _ = parseOpen([]string{"--argv", "--", "/usr/bin/code", "%F"})
	if !o.argv || !reflect.DeepEqual(o.extra, []string{"/usr/bin/code", "%F"}) {
		t.Fatalf("got %+v", o)
	}
	o, _ = parseOpen([]string{"--aumid=OpenAI.ChatGPT_x!App"})
	if o.aumid != "OpenAI.ChatGPT_x!App" || len(o.extra) != 0 {
		t.Fatalf("got %+v", o)
	}
}
