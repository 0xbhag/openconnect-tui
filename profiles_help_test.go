package main

import (
	"strings"
	"testing"
)

func TestProfilesHelp(t *testing.T) {
	m := model{activeOption: 3, activeTab: 1, focus: focusProfile, help: true}
	for _, populated := range []bool{false, true} {
		if populated {
			m.config.Profiles = []Profile{{Name: "Example"}}
		}
		view := m.View()
		if !strings.Contains(view, "add profile") {
			t.Error("missing add shortcut")
		}
		for _, action := range []string{"navigate profiles", "use selected profile", "edit profile", "delete profile"} {
			if strings.Contains(view, action) != populated {
				t.Errorf("help for %q with profiles present = %t", action, populated)
			}
		}
		if strings.Contains(view, "Enter") != populated {
			t.Errorf("unexpected Enter hint with profiles present = %t", populated)
		}
	}
}
