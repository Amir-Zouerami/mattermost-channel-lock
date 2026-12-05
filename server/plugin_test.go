package main

import (
	"net/http"
	"net/http/httptest"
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

	api.On("PublishWebSocketEvent", locksChangedEvent, mock.Anything, mock.Anything).Return()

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

func TestChannelText(t *testing.T) {
	p, api := setup(t, settings{LockedChannels: lockedID})
	api.On("GetSession", "admin-session").Return(&model.Session{UserId: adminID}, nil)
	api.On("GetSession", "member-session").Return(&model.Session{UserId: memberID}, nil)
	old := &model.Channel{Id: lockedID, Header: "old"}
	edited := &model.Channel{Id: lockedID, Header: "written in a locked channel"}

	for session, want := range map[string]string{"member-session": defaultRejection, "admin-session": "", "": ""} {
		_, reason := p.ChannelWillBeUpdated(&plugin.Context{SessionId: session}, edited, old)
		assert.Equal(t, want, reason, "session %q", session)
	}

	_, reason := p.ChannelWillBeUpdated(&plugin.Context{SessionId: "member-session"}, old, old)
	assert.Empty(t, reason, "changes that add no text pass")

	_, reason = p.ChannelWillBeUpdated(&plugin.Context{SessionId: "member-session"},
		&model.Channel{Id: openID, Header: "new"}, &model.Channel{Id: openID})
	assert.Empty(t, reason, "other channels are untouched")
}

func TestLocksEndpoint(t *testing.T) {
	hiddenID := model.NewId()
	request := func(p *Plugin, method, path, userID string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		if userID != "" {
			r.Header.Set("Mattermost-User-Id", userID)
		}
		w := httptest.NewRecorder()
		p.ServeHTTP(nil, w, r)
		return w
	}
	p, api := setup(t, settings{LockedChannels: lockedID + " " + hiddenID})
	api.On("HasPermissionToChannel", mock.Anything, lockedID, model.PermissionReadChannel).Return(true)
	api.On("HasPermissionToChannel", mock.Anything, hiddenID, model.PermissionReadChannel).Return(false)

	w := request(p, http.MethodGet, "/api/v1/locks", memberID)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"channel_ids":["`+lockedID+`"],"message":"`+defaultRejection+`"}`, w.Body.String())

	assert.Equal(t, http.StatusUnauthorized, request(p, http.MethodGet, "/api/v1/locks", "").Code)
	assert.Equal(t, http.StatusNotFound, request(p, http.MethodPost, "/api/v1/locks", memberID).Code)
	assert.Equal(t, http.StatusNotFound, request(p, http.MethodGet, "/other", memberID).Code)

	p, _ = setup(t, settings{LockedChannels: lockedID, AllowSystemAdmins: true})
	w = request(p, http.MethodGet, "/api/v1/locks", adminID)
	assert.JSONEq(t, `{"channel_ids":[],"message":"`+defaultRejection+`"}`, w.Body.String())
}
