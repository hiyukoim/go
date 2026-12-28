package bridgeconfig

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestArchiveOldChatsOption(t *testing.T) {
	for _, input := range []string{"unread_hours_threshold: 720\narchive_old_chats: true\n", "unread_hours_threshold: 720\narchive_old_chats: false\n"} {
		var cfg BackfillConfig
		dec := yaml.NewDecoder(strings.NewReader(input))
		dec.KnownFields(true)
		if err := dec.Decode(&cfg); err != nil {
			t.Fatalf("archive policy must be independently configurable: %v", err)
		}
		if cfg.UnreadHoursThreshold != 720 {
			t.Fatal("archive option must not alter unread threshold")
		}
	}
}

func TestArchiveOnCreate(t *testing.T) {
	for _, tc := range []struct {
		name                                                   string
		optIn, explicitlyArchived, resync, old, favorite, want bool
	}{
		{"old, default retains inbox", false, false, true, true, false, false},
		{"explicit remote archive retained", false, true, true, true, false, true},
		{"opt in archives old", true, false, true, true, false, true},
		{"opt in keeps favorite", true, false, true, true, true, false},
		{"opt in keeps recent", true, false, true, false, false, false},
		{"not initial resync", true, false, false, true, false, false},
		{"explicit archive even when favorite", true, true, true, true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := BackfillConfig{UnreadHoursThreshold: 720, ArchiveOldChats: tc.optIn}
			if got := cfg.ShouldArchiveOnCreate(tc.explicitlyArchived, tc.resync, tc.old, tc.favorite); got != tc.want {
				t.Fatalf("got %t, want %t", got, tc.want)
			}
		})
	}
}
