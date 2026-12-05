// Web app side of Channel Lock: replaces the message box of a locked channel with a notice.
// Plain JavaScript with no dependencies, so the file in this folder is the file the server serves.
"use strict";

(function () {
    const PLUGIN_ID = "dev.zouerami.channel-lock";
    const LOCKED = "data-channel-locked";
    const REFRESH_AFTER_MS = 30 * 1000;
    const STYLE = `
        [${LOCKED}] > :not(.channel-lock-notice) { display: none !important; }
        .channel-lock-notice {
            display: flex; align-items: center; justify-content: center; gap: 8px;
            margin: 0 16px 16px; padding: 12px 16px; text-align: center;
            border: 1px solid rgba(var(--center-channel-color-rgb, 61, 60, 64), 0.16);
            border-radius: 4px;
            background: rgba(var(--center-channel-color-rgb, 61, 60, 64), 0.04);
            color: rgba(var(--center-channel-color-rgb, 61, 60, 64), 0.75);
        }`;

    /** The channel that a message box writes to. */
    function channelOfBox(state, textboxId, inSidebar, path) {
        if (textboxId === "post_textbox") return state.entities.channels.currentChannelId;

        // Outside the sidebar, a reply box belongs to the Threads page, whose address names the thread.
        const threadId = inSidebar ? state.views.rhs.selectedPostId : path.match(/\/threads\/([a-z0-9]+)/)?.[1];
        return state.entities.posts.posts[threadId]?.channel_id;
    }

    class ChannelLock {
        initialize(registry, store) {
            this.store = store;
            this.locks = { channelIds: new Set(), message: "" };
            this.fetchedAt = 0;
            this.channelId = "";

            this.style = document.createElement("style");
            this.style.textContent = STYLE;
            document.head.appendChild(this.style);

            registry.registerWebSocketEventHandler(`custom_${PLUGIN_ID}_locks_changed`, () => this.refresh());
            registry.registerReconnectHandler(() => this.refresh());

            this.unsubscribe = store.subscribe(() => this.onChange());
            this.observer = new MutationObserver(() => this.schedule());
            this.observer.observe(document.body, { childList: true, subtree: true });
            this.refresh();
        }

        uninitialize() {
            this.unsubscribe?.();
            this.observer?.disconnect();
            clearTimeout(this.timer);
            this.timer = null;
            this.style?.remove();
            document.querySelectorAll(`[${LOCKED}]`).forEach((box) => this.unlock(box));
        }

        onChange() {
            const channelId = this.store.getState().entities.channels.currentChannelId;
            if (channelId !== this.channelId) {
                this.channelId = channelId;
                // Catches changes that send no event, such as a user becoming a system admin.
                if (Date.now() - this.fetchedAt > REFRESH_AFTER_MS) this.refresh();
            }
            this.schedule();
        }

        async refresh() {
            this.fetchedAt = Date.now();
            try {
                const response = await fetch(`${window.basename || ""}/plugins/${PLUGIN_ID}/api/v1/locks`, {
                    credentials: "same-origin",
                    headers: { "X-Requested-With": "XMLHttpRequest" },
                });
                if (!response.ok) return;
                const body = await response.json();
                this.locks = { channelIds: new Set(body.channel_ids), message: body.message };
                this.schedule();
            } catch (error) {
                console.warn("Channel Lock: cannot load the locked channels", error);
            }
        }

        // Many changes arrive together; handle them once.
        schedule() {
            if (this.timer) return;
            this.timer = setTimeout(() => {
                this.timer = null;
                this.apply();
            }, 30);
        }

        apply() {
            const state = this.store.getState();
            for (const textbox of document.querySelectorAll("#post_textbox, #reply_textbox")) {
                const box = textbox.closest(".post-create__container");
                if (!box) continue;
                const channelId = channelOfBox(
                    state,
                    textbox.id,
                    Boolean(textbox.closest("#rhsContainer")),
                    window.location.pathname,
                );
                if (this.locks.channelIds.has(channelId)) this.lock(box);
                else this.unlock(box);
            }
        }

        // Writes to the page only when something differs, so the observer does not loop.
        lock(box) {
            if (!box.hasAttribute(LOCKED)) box.setAttribute(LOCKED, "");
            let notice = box.querySelector(":scope > .channel-lock-notice");
            if (!notice) {
                notice = document.createElement("div");
                notice.className = "channel-lock-notice";
                notice.setAttribute("role", "status");
                box.appendChild(notice);
            }
            const text = `\u{1F512} ${this.locks.message}`;
            if (notice.textContent !== text) notice.textContent = text;
        }

        unlock(box) {
            if (box.hasAttribute(LOCKED)) box.removeAttribute(LOCKED);
            box.querySelector(":scope > .channel-lock-notice")?.remove();
        }
    }

    if (typeof window !== "undefined" && window.registerPlugin) {
        window.registerPlugin(PLUGIN_ID, new ChannelLock());
    }
    if (typeof module !== "undefined") {
        module.exports = { channelOfBox };
    }
})();
