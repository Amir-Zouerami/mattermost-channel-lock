package main

import (
	"io"
	"sync"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
)

// Plugin rejects anything that would write to a locked channel.
type Plugin struct {
	plugin.MattermostPlugin

	lock          sync.RWMutex
	configuration *configuration
}

// MessageWillBePosted blocks new messages and replies, including those from bots and webhooks.
func (p *Plugin) MessageWillBePosted(_ *plugin.Context, post *model.Post) (*model.Post, string) {
	// Join, leave and header change notices are written by the server itself.
	if post.IsSystemMessage() {
		return post, ""
	}
	if reason := p.refusal(post.ChannelId, post.UserId); reason != "" {
		return nil, reason
	}
	return post, ""
}

// MessageWillBeUpdated blocks edits.
func (p *Plugin) MessageWillBeUpdated(c *plugin.Context, newPost, oldPost *model.Post) (*model.Post, string) {
	if reason := p.refusal(oldPost.ChannelId, p.sessionUser(c)); reason != "" {
		return nil, reason
	}
	return newPost, ""
}

// FileWillBeUploaded blocks attachments, so that nothing is stored for a message that will be refused.
func (p *Plugin) FileWillBeUploaded(_ *plugin.Context, info *model.FileInfo, _ io.Reader, _ io.Writer) (*model.FileInfo, string) {
	return nil, p.refusal(info.ChannelId, info.CreatorId)
}

// refusal returns why the user may not write to the channel, or "" if they may.
func (p *Plugin) refusal(channelID, userID string) string {
	config := p.config()
	if !config.locked[channelID] {
		return ""
	}
	if config.allowSystemAdmins && userID != "" && p.API.HasPermissionTo(userID, model.PermissionManageSystem) {
		return ""
	}
	return config.rejection
}

// sessionUser is the person making the request, who need not be the author of the post.
func (p *Plugin) sessionUser(c *plugin.Context) string {
	if c == nil || c.SessionId == "" {
		return ""
	}
	session, appErr := p.API.GetSession(c.SessionId)
	if appErr != nil {
		p.API.LogWarn("Cannot read session", "error", appErr.Error())
		return ""
	}
	return session.UserId
}
