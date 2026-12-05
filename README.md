# Channel Lock for Mattermost

Make chosen channels read-only, on any edition, including **Team Edition**.

Mattermost keeps channel moderation for paid plans. Channel Lock covers the common case: a channel that people may read but nobody should write to, such as an archive, an announcement board or a default channel you do not want used.

![A locked channel, with a notice where the message box was](docs/locked-channel.png)

In the web and desktop apps the message box of a locked channel, and of its threads, is replaced by a notice. The server refuses the actions below whatever app is used. The mobile apps still show the message box and report an error on sending.

## Compatibility

| Mattermost Server | Works | Notes |
|---|---|---|
| 10.11 | Yes | Members can still edit the channel's header and purpose |
| 11.7 | Yes | Members can still edit the channel's header and purpose |
| 11.9 | Yes | |
| 12.1 | Yes | |
| 12.2 | Yes | |

These versions of **Team Edition** were tested in a browser. Versions older than 10.11 are not supported. Refusing header and purpose changes needs 11.9 or later.

## What a locked channel refuses

| Action | Blocked |
|---|---|
| New messages and replies | Yes |
| Messages from bots and incoming webhooks | Yes |
| Editing existing messages | Yes |
| File uploads | Yes |
| Pinning and unpinning messages | Yes |
| Changing the channel's name, header or purpose | Yes, from Mattermost 11.9. System admins still can |
| Join, leave and other system notices | No, the server writes these itself |
| Emoji reactions | No |
| Deleting messages | No |

The last two cannot be refused by a Mattermost server plugin. If people must not delete their own messages, restrict that in **System Console → User Management → Permissions**, which applies to the whole server, or archive the channel instead.

Anyone who gets past the interface, for example on mobile or through the API, receives an error such as `Post rejected by plugin. This channel is locked.`

### Keeping a default channel empty

Mattermost adds every new member to the default channel and announces it there. To keep that channel empty as well as locked, turn the announcements off:

```bash
mmctl config set ServiceSettings.ExperimentalEnableDefaultChannelLeaveJoinMessages false
```

## Requirements

- Mattermost Server 10.11 or later, see [Compatibility](#compatibility)
- Linux on `amd64` or `arm64`
- Plugin uploads enabled (`PluginSettings.EnableUploads`)

## Install

1. Download the `.tar.gz` from the [releases page](https://github.com/Amir-Zouerami/mattermost-channel-lock/releases), or [build it](#build-from-source).
2. In **System Console → Plugins → Plugin Management**, upload the file and enable **Channel Lock**.

Or with `mmctl`:

```bash
mmctl plugin add dev.zouerami.channel-lock-1.0.0.tar.gz
mmctl plugin enable dev.zouerami.channel-lock
```

## Configure

Open **System Console → Plugins → Channel Lock**.

| Setting | Meaning | Default |
|---|---|---|
| **Locked channels** | One channel per line, or separated by commas. Use a channel ID, or `team-url-name/channel-url-name` | empty |
| **Let system admins write** | System admins can still post, edit and upload | off |
| **Message shown to blocked users** | Replaces the default text, both in the notice and in errors | `This channel is locked.` |

Example:

```text
acme/announcements
acme/old-general
4xp9fdt7pbgmxfgrebk1ozkq8y
```

Prefer a channel ID if the channel might be renamed. A `team/channel` entry is looked up when the settings load, so after a rename it no longer matches. You can find a channel's ID under **View Info** in the channel menu, or with `mmctl channel search`.

An entry that matches no channel is skipped and written to the server log. The other entries stay locked.

## Build from source

You need Go (the version in `go.mod`), Node.js 22 or later for the web app's checks, `make` and GNU `tar`.

```bash
make all
```

The bundle is written to `dist/`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
