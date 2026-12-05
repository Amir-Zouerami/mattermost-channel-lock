package main

import (
	"fmt"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"
)

const defaultRejection = "This channel is locked."

// settings mirrors the settings declared in plugin.json.
type settings struct {
	LockedChannels    string
	AllowSystemAdmins bool
	RejectionMessage  string
}

// configuration is the parsed form of the settings. It is never changed after it is built.
type configuration struct {
	locked            map[string]bool
	allowSystemAdmins bool
	rejection         string
}

// OnConfigurationChange reads the settings and turns the listed channels into channel IDs.
func (p *Plugin) OnConfigurationChange() error {
	var raw settings
	if err := p.API.LoadPluginConfiguration(&raw); err != nil {
		return fmt.Errorf("load plugin configuration: %w", err)
	}

	next := &configuration{
		locked:            map[string]bool{},
		allowSystemAdmins: raw.AllowSystemAdmins,
		rejection:         strings.TrimSpace(raw.RejectionMessage),
	}
	if next.rejection == "" {
		next.rejection = defaultRejection
	}

	for _, entry := range splitEntries(raw.LockedChannels) {
		id, err := p.resolveChannel(entry)
		if err != nil {
			// One mistyped line must not leave the other channels unlocked.
			p.API.LogError("Cannot lock channel", "entry", entry, "error", err.Error())
			continue
		}
		next.locked[id] = true
		p.API.LogInfo("Locking channel", "entry", entry, "channel_id", id)
	}

	p.setConfig(next)
	// Open browser tabs ask again for the channels they may not write in.
	p.API.PublishWebSocketEvent(locksChangedEvent, map[string]any{}, &model.WebsocketBroadcast{})
	return nil
}

func (p *Plugin) setConfig(next *configuration) {
	p.lock.Lock()
	defer p.lock.Unlock()
	p.configuration = next
}

func splitEntries(list string) []string {
	return strings.FieldsFunc(list, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r' || r == ' ' || r == '\t'
	})
}

// resolveChannel accepts a channel ID or "team-name/channel-name".
func (p *Plugin) resolveChannel(entry string) (string, error) {
	team, name, isPath := strings.Cut(entry, "/")
	if !isPath {
		if !model.IsValidId(entry) {
			return "", fmt.Errorf("%q is neither a channel ID nor team/channel", entry)
		}
		return entry, nil
	}

	channel, appErr := p.API.GetChannelByNameForTeamName(
		strings.ToLower(team), strings.ToLower(name), true)
	if appErr != nil {
		return "", appErr
	}
	return channel.Id, nil
}

func (p *Plugin) config() *configuration {
	p.lock.RLock()
	defer p.lock.RUnlock()
	if p.configuration == nil {
		return &configuration{rejection: defaultRejection}
	}
	return p.configuration
}
