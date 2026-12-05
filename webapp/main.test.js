"use strict";

const assert = require("node:assert");
const { test } = require("node:test");
const { channelOfBox } = require("./main.js");

const state = {
    entities: {
        channels: { currentChannelId: "center" },
        posts: { posts: { sidebar: { channel_id: "in-sidebar" }, listed: { channel_id: "in-threads" } } },
    },
    views: { rhs: { selectedPostId: "sidebar" } },
};

test("each message box is matched to the channel it writes to", () => {
    assert.strictEqual(channelOfBox(state, "post_textbox", false, "/acme/channels/x"), "center");
    assert.strictEqual(channelOfBox(state, "reply_textbox", true, "/acme/channels/x"), "in-sidebar");
    assert.strictEqual(channelOfBox(state, "reply_textbox", false, "/acme/threads/listed"), "in-threads");
});

test("a thread that is not loaded or not named matches no channel", () => {
    assert.strictEqual(channelOfBox(state, "reply_textbox", false, "/acme/threads/unknown"), undefined);
    assert.strictEqual(channelOfBox(state, "reply_textbox", false, "/acme/threads"), undefined);
});
