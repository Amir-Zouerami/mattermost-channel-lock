package main

import (
	"net/http"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var (
	lockedID = model.NewId()
	namedID  = model.NewId()
	openID   = model.NewId()
	adminID  = model.NewId()
	memberID = model.NewId()
)

func setup(t *testing.T, raw settings) (*Plugin, *plugintest.API) {
	t.Helper()
	api := &plugintest.API{}
	api.On("LoadPluginConfiguration", mock.Anything).Run(func(args mock.Arguments) {
		*args.Get(0).(*settings) = raw
	}).Return(nil)
	api.On("GetChannelByNameForTeamName", "acme", "old-news", true).
		Return(&model.Channel{Id: namedID}, nil).Maybe()
	api.On("GetChannelByNameForTeamName", "acme", "missing", true).
		Return(nil, model.NewAppError("test", "not_found", nil, "", http.StatusNotFound)).Maybe()
	api.On("LogError", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Maybe()
	api.On("LogInfo", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Maybe()
	api.On("HasPermissionTo", adminID, model.PermissionManageSystem).Return(true).Maybe()
	api.On("HasPermissionTo", memberID, model.PermissionManageSystem).Return(false).Maybe()

	p := &Plugin{}
	p.SetAPI(api)
	assert.NoError(t, p.OnConfigurationChange())
	return p, api
}

func TestNewMessages(t *testing.T) {
	p, _ := setup(t, settings{LockedChannels: lockedID + "\nACME/Old-News"})

	for name, channelID := range map[string]string{"listed by ID": lockedID, "listed by name": namedID} {
		t.Run(name, func(t *testing.T) {
			post, reason := p.MessageWillBePosted(nil, &model.Post{ChannelId: channelID, UserId: memberID})
			assert.Nil(t, post)
			assert.Equal(t, defaultRejection, reason)
		})
	}

	t.Run("other channels are untouched", func(t *testing.T) {
		post, reason := p.MessageWillBePosted(nil, &model.Post{ChannelId: openID, UserId: memberID})
		assert.NotNil(t, post)
		assert.Empty(t, reason)
	})

	t.Run("server notices pass", func(t *testing.T) {
		post, reason := p.MessageWillBePosted(nil, &model.Post{
			ChannelId: lockedID, UserId: memberID, Type: model.PostTypeJoinChannel,
		})
		assert.NotNil(t, post)
		assert.Empty(t, reason)
	})
}

func TestSystemAdmins(t *testing.T) {
	for _, allowed := range []bool{false, true} {
		p, _ := setup(t, settings{LockedChannels: lockedID, AllowSystemAdmins: allowed})
		post, _ := p.MessageWillBePosted(nil, &model.Post{ChannelId: lockedID, UserId: adminID})
		assert.Equal(t, allowed, post != nil)
		post, _ = p.MessageWillBePosted(nil, &model.Post{ChannelId: lockedID, UserId: memberID})
		assert.Nil(t, post)
	}
}

func TestEditsAreJudgedByWhoEdits(t *testing.T) {
	p, api := setup(t, settings{LockedChannels: lockedID, AllowSystemAdmins: true})
	api.On("GetSession", "admin-session").Return(&model.Session{UserId: adminID}, nil)
	api.On("GetSession", "member-session").Return(&model.Session{UserId: memberID}, nil)
	old := &model.Post{ChannelId: lockedID, UserId: adminID}

	post, reason := p.MessageWillBeUpdated(&plugin.Context{SessionId: "member-session"}, old.Clone(), old)
	assert.Nil(t, post)
	assert.Equal(t, defaultRejection, reason)

	post, reason = p.MessageWillBeUpdated(&plugin.Context{SessionId: "admin-session"}, old.Clone(), old)
	assert.NotNil(t, post)
	assert.Empty(t, reason)

	post, _ = p.MessageWillBeUpdated(&plugin.Context{}, old.Clone(), old)
	assert.Nil(t, post, "an edit without a known editor is refused")
}

func TestUploads(t *testing.T) {
	p, _ := setup(t, settings{LockedChannels: lockedID, RejectionMessage: "  Read only.  "})

	_, reason := p.FileWillBeUploaded(nil, &model.FileInfo{ChannelId: lockedID, CreatorId: memberID}, nil, nil)
	assert.Equal(t, "Read only.", reason)

	_, reason = p.FileWillBeUploaded(nil, &model.FileInfo{ChannelId: openID, CreatorId: memberID}, nil, nil)
	assert.Empty(t, reason)
}

func TestBadEntriesDoNotUnlockTheRest(t *testing.T) {
	p, api := setup(t, settings{LockedChannels: "nonsense, acme/missing, " + lockedID})

	assert.Equal(t, map[string]bool{lockedID: true}, p.config().locked)
	api.AssertNumberOfCalls(t, "LogError", 2)
}
