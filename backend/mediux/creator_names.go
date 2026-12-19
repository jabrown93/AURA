package mediux

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"

	"golang.org/x/text/unicode/norm"
)

// Public cutover aliases from mediux-team/AURA c6741134, including accounts outside the directory.
//
//go:embed legacy_usernames.json
var legacyUsernames []byte

var creatorNamesMu sync.RWMutex
var creatorNames = buildCreatorNames(nil)

func normalizeUsername(name string) string {
	return strings.ToLower(norm.NFC.String(strings.TrimSpace(name)))
}

func buildCreatorNames(listed []apiDirectoryCreator) map[string]string {
	var cutover struct{ Users []apiDirectoryCreator }
	if err := json.Unmarshal(legacyUsernames, &cutover); err != nil {
		panic(err)
	}
	names := map[string]string{}
	// A later rename makes the cutover username another alias for the same ID.
	currentByID := map[string]string{}
	for _, user := range listed {
		if user.ID != "" && user.Username != "" {
			currentByID[user.ID] = user.Username
		}
	}
	for i, user := range cutover.Users {
		if current := currentByID[user.ID]; current != "" {
			names[normalizeUsername(user.Username)] = current
			cutover.Users[i].Username = current
		}
	}
	creators := append(cutover.Users, listed...)
	for _, user := range creators {
		if old := normalizeUsername(user.LegacyUsername); old != "" && user.Username != "" {
			names[old] = user.Username
		}
	}
	// A current username always wins over another account's legacy alias.
	for _, user := range creators {
		if user.Username != "" {
			names[normalizeUsername(user.Username)] = user.Username
		}
	}
	return names
}

// CurrentUsername resolves old mediux.pro names without rewriting saved sets or preferences.
func CurrentUsername(name string) string {
	key := normalizeUsername(name)
	creatorNamesMu.RLock()
	current := creatorNames[key]
	creatorNamesMu.RUnlock()
	if current != "" {
		return current
	}
	return strings.TrimSpace(name)
}

// CurrentUsernames keeps the highest rank when both names appear in a list.
func CurrentUsernames(names []string) []string {
	unique := make([]string, 0, len(names))
	seen := map[string]bool{}
	for _, name := range names {
		current := CurrentUsername(name)
		key := normalizeUsername(current)
		if !seen[key] {
			unique = append(unique, current)
			seen[key] = true
		}
	}
	return unique
}
