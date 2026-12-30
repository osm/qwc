package keys

import (
	"fmt"
	"slices"

	"github.com/osm/qwc/internal/config"
)

// Bindings belongs to one browser. Its zero value uses all default shortcuts.
type Bindings struct {
	custom map[*Action]string
}

var configurable = map[string]*Action{
	"spectate":         Spectate,
	"qtv":              WatchQTV,
	"webqtv":           WebQTV,
	"copy":             Copy,
	"play":             PlayDemo,
	"download":         Download,
	"cancel_download":  CancelDownload,
	"quit":             Quit,
	"refresh":          Refresh,
	"show_empty":       ToggleEmpty,
	"stats":            ShowStats,
	"sort":             SortLocal,
	"player_up":        RosterUp,
	"player_down":      RosterDown,
	"player_page_up":   RosterPageUp,
	"player_page_down": RosterPageDown,
}

func validKey(key string) bool {
	switch key {
	case "enter", "shift+up", "shift+down", "shift+pgup", "shift+pgdown":
		return true
	}
	return len(key) == 1 && key[0] >= '!' && key[0] <= '~'
}

func New(settings []config.Binding) (Bindings, error) {
	b := Bindings{custom: make(map[*Action]string)}
	for _, setting := range settings {
		if err := b.bind(setting); err != nil {
			return Bindings{}, err
		}
	}

	// Check conflicts after all overrides so keys can be swapped.
	for _, setting := range settings {
		action := configurable[setting.Action]
		other := b.conflict(action, setting.Key)
		if other != nil {
			return Bindings{}, fmt.Errorf(
				"config line %d: %q for %s conflicts with %s",
				setting.Line, setting.Key, setting.Action,
				actionName(other),
			)
		}
	}

	return b, nil
}

func (b Bindings) bind(setting config.Binding) error {
	line, name, key := setting.Line, setting.Action, setting.Key
	if !validKey(key) {
		const message = "config line %d: invalid key %q, use a " +
			"printable ASCII key, enter, shift+up, shift+down, " +
			"shift+pgup or shift+pgdown"
		return fmt.Errorf(message, line, key)
	}

	action, ok := configurable[name]
	if !ok {
		return fmt.Errorf(
			"config line %d: unknown action %q", line, name,
		)
	}
	if _, ok := b.custom[action]; ok {
		return fmt.Errorf(
			"config line %d: duplicate binding for %s", line, name,
		)
	}

	b.custom[action] = key
	return nil
}

func (b Bindings) conflict(target *Action, key string) *Action {
	contains := func(g group) bool { return slices.Contains(g, target) }

	for _, groups := range scopes {
		if !slices.ContainsFunc(groups, contains) {
			continue
		}

		for _, g := range groups {
			for _, a := range g {
				if a != target && b.matches(a, key) {
					return a
				}
			}
		}
	}
	return nil
}

func actionName(action *Action) string {
	for name, a := range configurable {
		if a == action {
			return name
		}
	}
	return "navigation"
}
