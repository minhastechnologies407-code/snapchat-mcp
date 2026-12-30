# Tools

## Available tools

| Tool | Mutation | Description |
| --- | --- | --- |
| `snapchat_accounts.list` | false | List locally registered accounts (not a network synchronization). |
| `snapchat_accounts.create` | true | Register an isolated local account record; this does not authenticate to Snapchat. |
| `snapchat_friends.list` | false | Synchronize confirmed friends over the standalone Atlas endpoint, refresh the send eligibility snapshot, and list nonexcluded friends. |
| `snapchat_media.upload` | true | Encrypt and upload PNG, JPEG or H.264/AAC MP4 (16 MiB maximum). Returns an account-bound media handle, never keys. Does not send or publish. |
| `snapchat_snaps.prepare` | false | Prepare and validate a direct/group snap packet without sending. Direct EEL and group TLS-only preparation are validated. |
| `snapchat_snaps.send` | true | Send an uploaded snap with exclusions, membership validation, durable idempotency, and matching RPC acknowledgment. Direct EEL and group TLS-only JPEG delivery are live-validated. Video snap delivery has not been live-tested. |
| `snapchat_requests.list` | false | Synchronize incoming friend requests through the standalone friend-request service. Filters ignored and excluded users; never accepts requests or marks them viewed. UUID cursors paginate a freshly synchronized full snapshot. |
| `snapchat_requests.sent_list` | false | List pending outgoing friend requests that this account has sent to other people, using the read-only standalone Atlas friend sync. Returns each pending request with username and display name where available and a total_pending count. Filters excluded users and self. Never sends, accepts, ignores, or changes any request. UUID cursors paginate a freshly synchronized full snapshot. |
| `snapchat_requests.cancel_sent` | true | Withdraw one pending outgoing friend request with the standalone friend-removal operation (RemoveFriends). Refuses a recipient that is a confirmed friend, that is locally excluded, or that has no pending outgoing request, and then changes nothing. Only a pending outgoing request is removed; never adds a friend, never sends a message. |
| `snapchat_profiles.get` | false | Read public Snapchat identity information for one recipient UUID, including username, display name, official/popular/chatbot flags. Enforces local exclusions. Does not return private profile information or modify friendships. |
| `snapchat_stories.status` | false | Read this account's latest story post timestamp and active story counters without opening stories. Counters do not establish whether a particular publication is visible or deleted. |
| `snapchat_stories.published` | false | List acknowledged story publications recorded by this service, with story IDs and idempotency keys. Local history only; does not verify current remote visibility, expiry, or deletion. |
| `snapchat_stories.prepare` | false | Prepare a friends-only My Story packet without publishing. Reports whether the audience is fresh, verified, nonempty, and allowed by exclusions; ignore_exclusions explicitly overrides exclusions for this request only. |
| `snapchat_stories.publish` | true | Publish uploaded media to friends-only My Story with an explicit friends or saved custom audience and durable idempotency. One friends-audience image publication was acknowledged by Snapchat. Exclusions apply by default; ignore_exclusions explicitly overrides them for this request only. Returns audience_not_verified without publishing if the audience is empty, stale, unverified, or includes an excluded viewer without an explicit override. |
| `snapchat_messages.prepare` | false | Build and validate an encrypted direct or group text packet without submitting it. |
| `snapchat_messages.send` | true | Send direct or group text using the native SDK encryption policy (EEL for direct texts; transport encryption for groups). Requires a synchronized conversation and durable idempotency key. Checks exclusions against synchronized membership; quoted replies are unavailable. |
| `snapchat_messages.list` | false | Fetch paginated text history from a synchronized conversation, newest server IDs first. Continue with the opaque next_cursor, bound to account/conversation and expiring after one hour. Media-only pages may have no text items and still have more history. Never marks messages read or opens snaps. |
| `snapchat_conversations.list` | false | Synchronize conversation metadata through the standalone native client. Does not open snaps or mark chats read. |
| `snapchat_accounts.verify_session` | false | Offline native messaging session initialization probe. Network and key writes remain disabled. |
| `snapchat_accounts.verify_keys` | false | Offline key restoration probe using pinned Snapchat WASM under Node; no network or key registration. Requires captured root key and installed runtime assets. |
| `snapchat_accounts.refresh` | true | Refresh a captured Snapchat session directly over HTTP, without a browser. Requires an unlocked OS keyring; never returns tokens. |
| `snapchat_accounts.get` | false | Get local account status. |
| `snapchat_capabilities.list` | false | Get operation availability and standalone protocol blockers. |
| `snapchat_exclusions.list` | false | List the account's persistent recipient exclusions. |
| `snapchat_exclusions.replace` | true | Replace all exclusions; an empty array clears them. No network action. |
| `snapchat_events.list` | false | Poll durable local events after a cursor. Remote Snapchat events require the standalone protocol. |
| `snapchat_jobs.preview` | false | Preview explicit recipient IDs against local exclusions. Does not verify friendship or send anything. |
| `snapchat_jobs.list` | false | List this account's persisted jobs. |
| `snapchat_jobs.get` | false | Get a job owned by this account. |
| `snapchat_jobs.cancel` | true | Cancel an existing job owned by this account. |
| `snapchat_messages.search` | false | Search one page of this conversation's text history by literal substring, optionally filtering sender UUID and matching case. Follow next_cursor to scan older pages; an empty result can still have more history. Cursors expire after one hour and are bound to account, conversation, and filters. Never opens snaps or marks messages read. |
| `snapchat_accounts.rename` | true | Rename a local account label without changing Snapchat identity, credentials, or profile. Records an event only when the label changes. |
| `snapchat_accounts.diagnostics` | false | Check local Node runtime, stored session material, installed runtime files, and account-scoped cache counts. Never contacts Snapchat or exports credentials. ready_for_verification is not a live authentication guarantee. |
| `snapchat_conversations.search` | false | Search cached conversation titles, IDs, or participant UUIDs without network access. Applies exclusions and optional participant_id filtering. Each result includes snapshot age; refresh conversations.list to update the cache. Cursor is the last returned conversation UUID; retain filters across pages. |
| `snapchat_groups.list` | false | List cached user-created groups with optional title/UUID query and participant UUID filtering. Applies exclusions and reports snapshot age. No remote membership changes or synchronization. Retain filters across cursor pages. |
| `snapchat_deliveries.list` | false | List this account's local delivery attempts and redacted receipts, optionally filtered by state. Orders by idempotency key, not time. Reuse next_cursor with the same filter; never sends or retries content. Only not_sent attempts permit same-key retry. |
| `snapchat_accounts.session_status` | false | Inspect this account's encrypted local session and runtime installation. Returns capture/refresh timestamps and a suggested next action, never credentials. No network requests; captured does not mean the session is still valid. Use accounts.verify_session for a live check. |
| `snapchat_inbox.poll` | false | Poll incoming texts and snap metadata without opening media or marking chats read. Returns a durable account-bound next_cursor, stable event IDs, and explicit synchronization errors/gap indicators. First poll may include recent backlog. Fetches bounded recent windows only for changed/uninitialized cached conversations; use messages.list for older history pagination. |
| `snapchat_friends.search` | false | Search the synchronized confirmed-friend snapshot by username, display name, or UUID. Applies exclusions, reports snapshot age, and never performs a network sync. Call friends.list to refresh. |
| `snapchat_recipients.resolve` | false | Resolve an exact username, UUID, or unique exact display name from the friend snapshot. Partial or ambiguous matches return candidates without choosing a recipient. Exclusions and self filtering apply; stale data does not prove send eligibility. |
| `snapchat_conversations.get` | false | Get one account-scoped cached conversation, including title, participants, version, and snapshot age. Blocks excluded participants. Refresh conversations.list first when missing or stale. |
| `snapchat_groups.get` | false | Get one cached user-created group and its participants. Blocks excluded members and reports snapshot age. Does not synchronize membership or open messages. |
| `snapchat_exclusions.add` | true | Atomically add one recipient UUID to this account's local exclusions without replacing other entries. Idempotent; no friendship or network change. |
| `snapchat_exclusions.remove` | true | Atomically remove one recipient UUID from this account's local exclusions without replacing other entries. Idempotent; no friendship or network change. |
| `snapchat_deliveries.get` | false | Look up this account's durable delivery status by idempotency key. Returns a redacted receipt and same-key retry eligibility; never sends or retries content. |
| `snapchat_media.upload_file` | true | Encrypt and upload a local PNG/JPEG/MP4 file from an operator-configured media root on the HTTP server host. Requires serve --media-root. Returns a media handle, not file contents or encryption keys. Does not send or publish. |
| `snapchat_accounts.logout` | true | Disconnect this service: remove the stored session and cancel queued jobs. Keeps account history, exclusions and delivery records. Does not sign out Chrome or mobile Snapchat, revoke tokens remotely, or stop a request already in flight. Reconnect using the connect command. |
| `snapchat_groups.prepare` | false | Prepare a rename or leave request for a synchronized group and validate the complete packet without submitting it. Actual group mutations remain unavailable because the server has not confirmed a successful change. |
| `snapchat_jobs.create` | true | Queue text for 1–25 explicit conversation UUIDs, immediately or at run_at (RFC3339). Encrypted at rest; executes while serve runs. Reusing the same key returns the same job. Destinations and exclusions are rechecked for each send. No automatic retries after failure or uncertainty. |
| `snapchat_jobs.run` | true | Run one due queued text job now and wait for per-destination results. Cannot replay running, completed or uncertain jobs. The background scheduler also claims due jobs, so a conflict may mean it already started. |

## Unavailable operations

| Operation | Status | Reason |
| --- | --- | --- |
| `stories.get` | UNSUPPORTED | Owned story metadata adapter is implemented but has not been live-validated; a renewed signed-in session is required before enabling it. |
| `stories.delete` | UNSUPPORTED | Standalone story deletion is not implemented or validated. The signed-in Public Profile manager does not expose friends-only My Story deletion. Delete the story in the Snapchat mobile app; no deletion was submitted. |
| `groups.rename` | UNSUPPORTED | Native request preparation is validated, but the server did not confirm success. Use groups.prepare to validate without submitting. |
| `accounts.login` | UNSUPPORTED | Unavailable standalone operation. |
| `friends.add` | UNSUPPORTED | Unavailable standalone operation. |
| `friends.remove` | UNSUPPORTED | Unavailable standalone operation. |
| `friends.block` | UNSUPPORTED | Unavailable standalone operation. |
| `friends.unblock` | UNSUPPORTED | Unavailable standalone operation. |
| `requests.accept` | UNSUPPORTED | Unavailable standalone operation. |
| `requests.reject` | UNSUPPORTED | Unavailable standalone operation. |
| `search.users` | UNSUPPORTED | Unavailable standalone operation. |
| `stories.list` | UNSUPPORTED | Unavailable standalone operation. |
| `messages.react` | UNSUPPORTED | Unavailable standalone operation. |
| `messages.save` | UNSUPPORTED | Unavailable standalone operation. |
| `messages.delete` | UNSUPPORTED | Unavailable standalone operation. |
| `groups.create` | UNSUPPORTED | Unavailable standalone operation. |
| `groups.add_members` | UNSUPPORTED | Unavailable standalone operation. |
| `groups.remove_members` | UNSUPPORTED | Unavailable standalone operation. |
| `snaps.open` | UNSUPPORTED | Unavailable standalone operation. |
| `stories.view` | UNSUPPORTED | Unavailable standalone operation. |
| `conversations.mark_read` | UNSUPPORTED | Unavailable standalone operation. |

## Notes

- Tool names use the MCP prefix `snapchat_` followed by the operation name with dots replaced by underscores.
- The service exposes 50 available tools and 21 unavailable operations today.
- `requests.cancel_sent` (withdrawing a pending outgoing friend request) is implemented but currently blocked: the web gateway answers `RemoveFriends` with HTTP 301 and the mobile gateway rejects the browser token. The code remains in place and is marked unsupported until a working gateway is found.
- Read tools run against the signed-in account. Write tools require an explicit target such as a username, conversation ID, or confirmation flag.
- Confirmed friends are never touched unless a tool is called with that exact username. Actions run one at a time with a pause between actions.

## Explicitly unsupported product areas

These are outside this client's scope and are not exposed as tools:

- Voice and video calls
- Lenses
- Spotlight
- Snap Map
- Snapchat+ billing and subscription management
