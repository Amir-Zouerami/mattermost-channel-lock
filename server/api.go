package main

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
)

// locksChangedEvent reaches the web app as "custom_<plugin id>_locks_changed".
const locksChangedEvent = "locks_changed"

// locks is what the web app needs to show a user which channels are closed to them.
type locks struct {
	ChannelIDs []string `json:"channel_ids"`
	Message    string   `json:"message"`
}

// ServeHTTP answers GET /api/v1/locks for the signed in user.
func (p *Plugin) ServeHTTP(_ *plugin.Context, w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("Mattermost-User-Id")
	switch {
	case userID == "":
		http.Error(w, "Not signed in", http.StatusUnauthorized)
	case r.Method != http.MethodGet || r.URL.Path != "/api/v1/locks":
		http.NotFound(w, r)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if err := json.NewEncoder(w).Encode(p.locksFor(userID)); err != nil {
			p.API.LogWarn("Cannot send locks", "error", err.Error())
		}
	}
}

// locksFor lists the locked channels the user can read but not write in. Channels the user cannot
// read are left out, so that their IDs are not given away.
func (p *Plugin) locksFor(userID string) locks {
	config := p.config()
	result := locks{ChannelIDs: []string{}, Message: config.rejection}
	if config.allowSystemAdmins && p.isSystemAdmin(userID) {
		return result
	}
	for channelID := range config.locked {
		if p.API.HasPermissionToChannel(userID, channelID, model.PermissionReadChannel) {
			result.ChannelIDs = append(result.ChannelIDs, channelID)
		}
	}
	slices.Sort(result.ChannelIDs)
	return result
}
