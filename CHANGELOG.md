# Changelog

## 23.12.2026, Version 4.4.0

- keep integration keys out of errors and logs. `PingHeartbeat`, `CreateSingleSeries`, `CreateMultipleSeries` and `CreateEvent` with a key in `CreateEventInput.URL` send the key in the URL. When such a request failed, the whole key was in the returned error, and in the lines that the HTTP client writes to stderr for every failed attempt. It was also in the error when an error page repeated the URL, and in the debug output. It is now replaced by `[REDACTED]`, also in the `URL` of a `*url.Error`, and `errors.Is` and `errors.As` work as before. Logs written by earlier versions can still contain keys [#89](https://github.com/iLert/ilert-go/pull/89)
- require Go 1.26, the oldest supported version. Before, it was Go 1.20 [#89](https://github.com/iLert/ilert-go/pull/89)
- update the HTTP client resty from 2.7.0 to 2.17.2 and `golang.org/x/net` to 0.65.0, which has no known vulnerabilities. ilert-go did not use the vulnerable code of the old version [#89](https://github.com/iLert/ilert-go/pull/89)
- with the new resty, a failed attempt is logged as `WARN RESTY` instead of `ERROR RESTY`, and an `ERROR RESTY` line follows when the last attempt failed. The debug output now also has the requests that got no response, and the cookies that are sent. The requests and results of all operations stay the same, apart from the version in the `User-Agent` [#89](https://github.com/iLert/ilert-go/pull/89)
- fix a panic on the first retry when a wait time in `WithRetry` is 0 [#89](https://github.com/iLert/ilert-go/pull/89)

## 23.11.2026, Version 4.3.0

- add agents: `CreateAgent`, `GetAgent`, `GetAgents`, `SearchAgent`, `UpdateAgent` and `DeleteAgent`, with the `Agent`, `AgentMcpServer`, `AgentMcpServerCredentials`, `AgentMcpTool`, `AgentMcpToolInputOverwrite`, `AgentMcpToolInputValues` and `AgentRcaPolicy` types and the `AgentStatus`, `AgentAutonomyLevel`, `AgentRcaPolicyType` and `AgentMcpToolInputType` constants. Agents are early access: the operations call `/api/beta/agents` and send the `ilert-beta` header the API requires there, and it may change or be removed while it is in early access [#87](https://github.com/iLert/ilert-go/pull/87)
- the API replaces an agent with what `UpdateAgent` sends and clears most fields it leaves out, among them the avatar and the MCP servers and tools, so send the agent as `GetAgent` returned it with the changes applied. `GetAgents` returns the agents with their MCP servers and tools only when `Include` asks for them. `AdditionalInstructions`, `RcaPolicy` and `AutonomyLevel` are only taken from accounts in the beta program, the API ignores them for every other account and keeps what is stored. `CustomConfig`, `RepositoryConfig`, `EnableCodingSessions` and `EnablePullRequestReviews` are not available to customer accounts, the API rejects a value with a 400, except a `CustomConfig` from an account outside the beta program, which it ignores like the fields above [#87](https://github.com/iLert/ilert-go/pull/87)
- the API stores the MCP servers and tools of an agent as free-form objects. An agent sends them back exactly as they were read while `McpServers` and `McpTools` are left unchanged, so fields the types do not know, a server saved without its active flag and a credential reference without an id are kept as they are. `CustomConfig` and `RepositoryConfig` are raw JSON for the same reason [#87](https://github.com/iLert/ilert-go/pull/87)
- MCP servers are referenced by their name, such as `ilert-workforce-github-mcp`, not by their short name. `AgentMcpToolInputValues` decodes the values of a tool input whether the API returns them as a list, a single value, or numbers and booleans, and writes them as a list of strings [#87](https://github.com/iLert/ilert-go/pull/87)
- add credentials: `CreateCredential`, `GetCredential`, `GetCredentials`, `SearchCredential` and `DeleteCredential`, with the `Credential` type and the `CredentialType` and `CredentialOAuthMethod` constants. Credentials are early access behind `/api/beta/credentials`, like agents. There is no `UpdateCredential`: the API rejects every update, a changed credential has to be deleted and created again. `SecretValue` is only sent on create, the API never returns it [#87](https://github.com/iLert/ilert-go/pull/87)
- add actions: `CreateAction`, `GetAction`, `GetActions`, `SearchAction`, `UpdateAction` and `DeleteAction`, with the `Action` and `ActionTriggerEventDelay` types and the `ActionEntityKind`, `ActionDispatchMode`, `ActionTriggerEvents`, `ActionTransport`, `ActionOrigin` and `ActionStatus` constants. Actions are early access behind `/api/beta/actions`, like agents, and ilert enables them account by account. `Config`, `Steps`, `FieldMapping` and `Inbound` are raw JSON, since their shape depends on the template. The API merges an update onto an action, so `UpdateAction` sends the fields an action leaves empty as empty values, which clears them, like the other updates, and leaves out the read-only fields and the transport. Deleting the mirror of an alert action, which the API lists among the actions, deletes the alert action [#87](https://github.com/iLert/ilert-go/pull/87)
- add `WithEarlyAccess` and `Client.EarlyAccessEnabled`: a client has to opt in to each early access API by its path under `/api/beta`, such as `ilert.WithEarlyAccess("actions", "agents", "credentials")` for `/api/beta/actions`, `/api/beta/agents` and `/api/beta/credentials`. The operations of an API it is not opted in to fail with an `EarlyAccessDisabledError` before anything is sent, so code only depends on an early access contract it opted in to, and opting in to one does not opt in to the next. An early access API may change or be removed, even in a minor version, and the name of an API that leaves early access stays accepted by `WithEarlyAccess`, without effect [#87](https://github.com/iLert/ilert-go/pull/87)
- add `AlertSource.AutoRaiseAlerts`, which raises the priority of all pending alerts to high when support hours referenced by their id begin. The inline `SupportHours` keeps its own `AutoRaiseAlerts`, which only applies to it. With referenced support hours, the API sets the value from every write: nil leaves the field out, which turns it off, so send the current value to keep it [#88](https://github.com/iLert/ilert-go/pull/88)

## 02.11.2026, Version 4.2.1

- fix adding a branch to a call flow node that already has branches, such as a new option on an IVR menu: `CallFlowBranch.ID` was sent as `"id": 0` for a new branch, which the API rejects on such a node with a 400, `You have provided a branch id 0 in node <id>, which does not exist`. An id of 0 is now left out, and the API creates the branch. Creating a call flow was not affected, the API accepts an id of 0 there [#86](https://github.com/iLert/ilert-go/pull/86)

## 26.10.2026, Version 4.2.0

- add the `DEFINE_BRANCHES` call flow node as `CallFlowNodeType.DefineBranches`, along with `CallFlowNodeMetadata.Definitions` and the `CallFlowNodeMetadataDefinition` type. Each definition names a branch and holds the conditions that select it, and the node's branches match a definition with the condition `context.matchingBranchName == '<branch name>'`. The API takes 1 to 8 definitions with unique branch names [#85](https://github.com/iLert/ilert-go/pull/85)
- add the `ivy` AI voice model as `CallFlowNodeMetadataAIVoiceModel.Ivy`. The API accepts it on audio message, IVR menu, PIN code, voicemail and agentic nodes [#85](https://github.com/iLert/ilert-go/pull/85)
- add the `GRID` status page layout as `StatusPageLayout.Grid`. It is the only layout the API allows on a status page with more than 100 services [#85](https://github.com/iLert/ilert-go/pull/85)

## 11.10.2026, Version 4.1.0

- add `SupportHour.SupportWindows` and the `SupportWindow` type: the complete weekly coverage of a support hour as a list of windows, each covering `[From, To)`, which can say what one window per day cannot: several windows a day, windows across midnight or the weekend, and the whole week. A `To` at or before `From` wraps past Sunday midnight, and a `From` equal to `To` is the whole week. The API returns the windows merged and in ascending order of `From`, and the whole week as `MONDAY 00:00` to `MONDAY 00:00` [#84](https://github.com/iLert/ilert-go/pull/84)
- `SupportWindows` is a pointer to a slice, so a write can send `"supportWindows":[]`, which clears the weekly coverage, while nil leaves the field out. When it is sent it is the whole coverage. Leave `SupportDays` nil next to it: the API rejects the two with a 400 when they describe different coverage, which is what a `SupportDays` read before changing the windows does. A write takes at most 84 windows, in whole minutes [#84](https://github.com/iLert/ilert-go/pull/84)
- `SupportHour.SupportDays` keeps working as before for coverage of one window per day. A response always carries it, but once the coverage needs more than that it only reports the first window of each day, a window running to midnight ending at 23:59, and `SupportWindows` carries the complete coverage. `SupportWindows` is nil whenever `SupportDays` describes the coverage exactly. Sending back exactly the `SupportDays` that was read keeps such coverage, sending a different one is rejected with a 400, as is a write that carries neither field [#84](https://github.com/iLert/ilert-go/pull/84)
- the inline `SupportHours` of an alert source stays one window per day and the API rejects windows there: coverage that needs them has to be a support hour of its own, referenced by its id [#84](https://github.com/iLert/ilert-go/pull/84)

## 07.10.2026, Version 4.0.0 - incidents split into operational incidents and status updates

- **Breaking:** the type called `Incident` up to 3.x is renamed to `StatusUpdate` and moves from `/api/incidents` to `/api/status-updates`. The API now serves two different entities on `/api/incidents` depending on the API contract version of the token: version 1 still gets these status updates, version 2 and later get operational incidents. A 3.x client with a newer token therefore decoded operational incidents into the status update struct. `/api/status-updates` serves status updates to every token, so the renamed operations work regardless of the contract version [#83](https://github.com/iLert/ilert-go/pull/83)
- the renames, each with its input and output types, and `IncidentID` becomes `StatusUpdateID` on the inputs [#83](https://github.com/iLert/ilert-go/pull/83):
  - `CreateIncident` → `CreateStatusUpdate`, `GetIncidents` → `GetStatusUpdates`, `GetIncident` → `GetStatusUpdate`, `UpdateIncident` → `UpdateStatusUpdate`
  - `GetIncidentSubscribers` → `GetStatusUpdateSubscribers`, `AddIncidentSubscribers` → `AddStatusUpdateSubscribers`, `GetIncidentAffected` → `GetStatusUpdateAffected`
  - `IncidentStatus`/`IncidentStatusAll` → `StatusUpdateStatus`/`StatusUpdateStatusAll`, `IncidentInclude`/`IncidentIncludeAll` → `StatusUpdateInclude`/`StatusUpdateIncludeAll`
  - `IncidentType`/`IncidentTypeAll` → `SubscriberType`/`SubscriberTypeAll`, since the values are the type of a `Subscriber` and not of either entity
  - `Service.Incidents` → `Service.StatusUpdates` and `ServiceInclude.Incidents` → `ServiceInclude.StatusUpdates`. The include the API takes is still called `incidents`, and it returns the open status updates of the service: at most 10 created within the last 90 days, each from the minute after it was created (verified against the API on 01.10.2026)
- **Breaking:** `Incident`, `IncidentStatus`, `IncidentInclude`, `CreateIncident`, `GetIncidents`, `GetIncident`, `UpdateIncident`, `GetIncidentSubscribers`, `AddIncidentSubscribers` and `GetIncidentAffected` keep their names but now operate on the operational incident. Code that only changes its import from `/v3` to `/v4` can still compile, for example `GetIncidents(nil)`, and then reads a different entity: review every use of these names when upgrading [#83](https://github.com/iLert/ilert-go/pull/83)
- **Breaking:** remove the uptime monitors: `UptimeMonitor`, `UptimeMonitorCheckParams`, the `UptimeMonitorStatuses`, `UptimeMonitorRegions` and `UptimeMonitorCheckTypes` constants and the `CreateUptimeMonitor`, `GetUptimeMonitor`, `GetUptimeMonitors`, `SearchUptimeMonitor`, `UpdateUptimeMonitor`, `DeleteUptimeMonitor` and `GetUptimeMonitorsCount` operations. ilert [discontinued uptime monitoring](https://docs.ilert.com/developer-docs/api-version-history/discontinuation-of-uptime-monitoring) after 30.06.2024 and the API has answered every uptime monitor request with a 404 since, so none of them could succeed anymore. Their deprecation note announced the removal for this major version [#83](https://github.com/iLert/ilert-go/pull/83)
- **Breaking:** fix `GetStatusUpdateAffected` failing on every response: the API returns `statusPagesInfo` as a list with one entry per status page, not the single object the spec documents, so `Affected.StatusPagesInfo` is now a `[]UIMenuItem`. `GetIncidentAffected` shares the type and decodes the same way (verified against the API on 01.10.2026). Note that without `SendNotification` the API only counts the status pages for a status update, the list and both subscriber counts stay empty [#83](https://github.com/iLert/ilert-go/pull/83)
- add the operational `Incident` with its number, title, summary, status, severity, the users who declared and resolved it, its chat channel, conference bridge, affected services and responders, along with `IncidentChannel`, `IncidentConferenceBridge`, `IncidentResponder` and the `IncidentStatus`, `IncidentInclude`, `IncidentResponderStatus`, `IncidentResponderRole`, `IncidentChannelType` and `IncidentConferenceBridgeType` constants. Every incident operation needs a token on API contract version 2 or later, a token on version 1 is answered with status updates on the same paths. A title and a severity are required to create one, the published spec documents the severity as optional. Incidents cannot be deleted through the API, it answers with a 400 and asks to resolve them instead, which is why there is no `DeleteIncident` (verified against the API on 01.10.2026) [#83](https://github.com/iLert/ilert-go/pull/83)
- `UpdateIncident` only writes the title, summary, status, severity and affected services. The SDK leaves out an empty title, summary, status or severity, which the API keeps as they are: an update does not have to carry the whole incident, but it cannot clear the summary either. `Incident.AffectedServices` has no `omitempty` on purpose: a nil slice is sent as null and leaves the affected services untouched, a non-nil empty slice removes all of them. The channel, conference bridge and responders are read-only through these operations [#83](https://github.com/iLert/ilert-go/pull/83)
- add `GetIncidentsInput.Severity`. `GetIncidents` and `GetStatusUpdates` only send the paging parameters the caller set, and the API answers a `max-results` above 100 with a 400, as it does above 25 when anything is included and, for incidents, above 11 when including `alertCount` [#83](https://github.com/iLert/ilert-go/pull/83)
- add `CreateIncidentStatusUpdate` behind `/api/incidents/{id}/status-updates`, publishing a status update for an incident. It returns the same `StatusUpdate` the status update operations work with, and like `CreateStatusUpdate` the status update has to affect at least one service or the API rejects it with a 400 [#83](https://github.com/iLert/ilert-go/pull/83)
- add the postmortems of an incident: `GetIncidentPostmortems`, `GetIncidentPostmortem`, `RequestIncidentPostmortem`, `LinkIncidentPostmortem`, `UpdateIncidentPostmortem` and `DeleteIncidentPostmortem`, with the `Postmortem`, `PostmortemRequest`, `PostmortemRequestReference` and `PostmortemRequestChannel` types and the `PostmortemStatus`, `PostmortemEditorialStatus` and `PostmortemVisibility` constants [#83](https://github.com/iLert/ilert-go/pull/83)
- an incident keeps one postmortem: requesting or linking another one is rejected unless `Overwrite` is set, which deletes the existing one first. The API only enforces this for requests sent one after another, ten links for the same incident sent in parallel created nine and ten postmortems in two runs, so send them one at a time (verified against the API on 01.10.2026). `RequestIncidentPostmortem` generates the document asynchronously and needs the postmortem feature on the account, and only Slack channels are taken into account, the API drops channels of any other type from the request without an error. `UpdateIncidentPostmortem` only accepts turning a postmortem into a `LINKED` one with a `LinkURL`, or changing the link and visibility of one that already is. Linking and updating set the visibility to `NONE` when it is left empty. A token on API contract version 1 is not rejected by these operations: the API reads the incident id as the id of a status update and acts on its postmortems instead [#83](https://github.com/iLert/ilert-go/pull/83)
- these operations only return the id, status, visibility, markdown url, link url, error message, creator and creation date of a postmortem. The title, editorial status, update date, markdown content and incident are part of the documented schema but left empty by them [#83](https://github.com/iLert/ilert-go/pull/83)
- add `GetIncidentLogEntries` and `GetStatusUpdateLogEntries` behind `/api/incidents/{id}/log-entries` and `/api/status-updates/{id}/log-entries`, with the `IncidentLogEntry` and `StatusUpdateLogEntry` types. They are documented in the companion spec next to the early access endpoints, but marked stable. `From` and `Until` have to be set together, which the SDK checks before sending the request. Incident timelines come newest first and status update timelines oldest first, and two API quirks are documented on the operations: paging with `StartIndex` skips entries on every page after the first, and once a token exceeds its limit of 120 calls per minute, which every call of the token counts towards, the timeline endpoints answer with a 429 and then with a 403 `authentication failed` for about a minute (verified against the API on 02.10.2026) [#83](https://github.com/iLert/ilert-go/pull/83)
- add `StatusUpdate.History` and `StatusUpdateHistoryEntry`. `StatusUpdateInclude.History` already existed, but there was no field for the API to return the history into. Also add the read-only `StatusUpdate.IncidentID`, the operational incident a status update was published for, and `Updater` and `UpdatedAt` on the history entries; the API returned all three without the SDK reading them [#83](https://github.com/iLert/ilert-go/pull/83)
- fix filtering status updates by state: the filter was sent as `state`, the API only reads `states`, so it was silently ignored and every status update came back [#83](https://github.com/iLert/ilert-go/pull/83)
- fix `CreateStatusUpdate` reporting a successfully created status update as an error: the API answers 201, not the documented 200 that was the only accepted status [#83](https://github.com/iLert/ilert-go/pull/83)
- fix `AddStatusUpdateSubscribers` reporting a successful add as an error: the API answers 202 without a body, which was decoded as JSON and failed with `unexpected end of JSON input`. Adding a subscriber that is already subscribed is still rejected with a 400, by `AddIncidentSubscribers` as well [#83](https://github.com/iLert/ilert-go/pull/83)
- fix the operations returning a status update or an automation rule failing to decode once one of its services has labels: the API renders the labels of a service nested in either as `{"entry":[{"key":…,"value":…}]}` instead of an object. `Service` now reads both shapes. The API still carried out a create or update that failed this way, so retrying a create made a duplicate (verified against the API on 02.10.2026) [#83](https://github.com/iLert/ilert-go/pull/83)

## 25.09.2026, Version 3.26.0

- add `GetCallFlowNumbers`, `GetCallFlowNumber` and `SearchCallFlowNumber` behind `/api/call-flow-numbers`, along with `CallFlowNumberState`, `CallFlowNumberStateFilter` and `CallFlowNumberInclude`. These are the numbers of the account and the call flow each one is assigned to, which is a different entity from the `/api/numbers` list behind `GetNumbers`: that one returns the phone numbers ilert sends voice and SMS notifications from [#82](https://github.com/iLert/ilert-go/pull/82)
- add `State` and `AssignedTo` to `CallFlowNumber`, and move the type from `call_flow.go` to its own file. `AssignedTo` is only part of a response when `CallFlowNumberInclude.AssignedTo` is requested, and only on a number that is in use. `CallFlowNumberStateFilter.Any` is a filter value only, the API never returns it on a number, which is why the filter and the state have separate constant sets [#82](https://github.com/iLert/ilert-go/pull/82)
- add `GetCurrentAccount` behind `/api/tenants/current`, with the `Account` and `AccountSubscription` types and the `AccountLanguage`, `AiMode` and `SubscriptionStatus` constants. `Account.ApplicationFeatures` is deliberately not mirrored as a constant list: the API documents the set as growing with every feature ilert ships and not part of the stable contract. `Account.AllowAI` is returned by the API but missing from the published spec, and is included here (verified against the API on 16.09.2026) [#82](https://github.com/iLert/ilert-go/pull/82)
- add the label discovery endpoints for the three entities that carry labels: `GetAlertLabelKeys`/`GetAlertLabelValues`, `GetServiceLabelKeys`/`GetServiceLabelValues` and `GetTelemetrySourceLabelKeys`/`GetTelemetrySourceLabelValues`, with the shared `LabelKey` and `LabelValue` types. They list the distinct label keys and the values used for one key, which is what a label filter has to be built from [#82](https://github.com/iLert/ilert-go/pull/82)
- the label endpoints take `StartIndex` and `MaxResults`, and the SDK only sends what the caller set: the two families page differently and an invented default would break one of them. The alert label endpoints enforce a fixed page size, rejecting any `max-results` other than 100 and any `start-index` that is not a multiple of it with a 400, exposed as `AlertLabelPageSize`. The service and telemetry source ones page freely up to `LabelMaxResults` (1000), so the spec text about a fixed page size only holds for alerts (verified against the API on 16.09.2026) [#82](https://github.com/iLert/ilert-go/pull/82)
- `GetAlertLabelKeys` and `GetAlertLabelValues` read through a cache when no `Query` is set: five minutes for the first three pages of the keys, two minutes for the first page of the values. The labels of a freshly created alert can take that long to show up, and an account whose labels were listed while it had none keeps answering with an empty list until the entry expires. Setting `Query` bypasses the cache. Documented on the methods, since it is easy to mistake for a broken endpoint [#82](https://github.com/iLert/ilert-go/pull/82)
- `GetAlertLabelKeys` and `GetAlertLabelValues` return an empty list to callers with the guest or stakeholder role. The API answers them with an empty object where every other label endpoint answers with an empty list, and the SDK reads that as no labels instead of failing to decode it (verified against the API on 25.09.2026) [#82](https://github.com/iLert/ilert-go/pull/82)
- add `GetServiceTopology` behind `/api/services/topology`, with the `ServiceGraph` and `ServiceNode` types. Its `Labels` input is a single condition expression (`==`, `!=`, `in`, `not_in`, combined with `and`), the same one the API takes for the labels filter of its service, alert and telemetry source lists, so it is typed as a `*string` rather than a slice. `ServiceGraph.Edges` is the rendering projection of the dependencies and only carries the edge id, both service ids and the type; the full edge still comes from `GetServiceDependency`. The endpoint is gated behind the `TOPOLOGY` tenant feature and answers 402 `FEATURE_REQUIRED` without it [#82](https://github.com/iLert/ilert-go/pull/82)
- add `PublishServiceStatus` behind `/api/services/{id}/publish-status`, which makes the latest status change of a service visible on status pages when it was kept internal. Such a change is recognizable by a non-empty `PublicStatus`, read through `ServiceInclude.PublicStatus`: the API only returns it while it differs from `Status`. The required `Status` input guards against publishing a status change that happened in the meantime: the API answers 409 and publishes nothing when it does not match the current status, and answers 409 as well when there is no internal change to publish. Note that the client classifies a 409 as a transient conflict and retries it before surfacing it as a `*RetryableAPIError`, and that the service returned by the endpoint carries no `PublicStatus`, so the published status has to be read back through `ServiceInclude.PublicStatus` (verified against the API on 16.09.2026) [#82](https://github.com/iLert/ilert-go/pull/82)
- add the chat channel messages behind `/api/chat-channels/{channelId}/messages`: `GetChatChannelMessages`, `GetChatChannelMessage`, `CreateChatChannelMessage`, `UpdateChatChannelMessage` and `DeleteChatChannelMessage`, with the `ChatChannelMessage` type and the `ChatChannelType`, `ChatChannelMessageAuthorType`, `ChatChannelMessageContentType` and `ChatChannelMessageStyle` constants. For the channel type `ALERT` the channel id is the id of the alert, and the author of anything written through these endpoints is the user the API key or access token belongs to [#82](https://github.com/iLert/ilert-go/pull/82)
- add the thread replies behind the same channel: `GetChatChannelThreadReplies`, `GetChatChannelThreadReply`, `CreateChatChannelThreadReply`, `UpdateChatChannelThreadReply` and `DeleteChatChannelThreadReply`, with the `ChatChannelThreadReply` type. A message becomes a thread with its first reply [#82](https://github.com/iLert/ilert-go/pull/82)
- add the reactions on both: `AddChatChannelMessageReaction`, `RemoveChatChannelMessageReaction`, `AddChatChannelThreadReplyReaction` and `RemoveChatChannelThreadReplyReaction`, with the `ChatChannelMessageReaction` type. They are their own endpoints rather than a field on the message, they always answer with the updated message or reply, and reacting twice with the same code is rejected with a 400 [#82](https://github.com/iLert/ilert-go/pull/82)
- `DeleteChatChannelMessage` and `DeleteChatChannelThreadReply` return the deleted entity instead of an empty output, unlike every other delete in this SDK. The API deletes softly: the entity stays in the list with `Deleted` set and its content replaced by a `<Deleted on ...>` placeholder, and it answers 200 with that body rather than 204 (verified against the API on 17.09.2026) [#82](https://github.com/iLert/ilert-go/pull/82)
- every chat operation sends the required `channel-type` query parameter. The API answers `400 channelId and channelType must not be null` without it, so it is an input on every one of them rather than an optional filter [#82](https://github.com/iLert/ilert-go/pull/82)
- `ChatChannelMessage.MessageStyle` is worth checking before rendering a message in your own interface. ilert uses styles other than `DEFAULT` internally, for example for the intermediate steps of its AI agents, and the API documents that only `DEFAULT` should be displayed [#82](https://github.com/iLert/ilert-go/pull/82)
- add `GetCallFlowSessions`, `GetCallFlowSession` and `GetCallFlowSessionData` behind `/api/call-flow-sessions`, with the `CallFlowSession` type and the `CallFlowSessionStatus` constants. A session is one inbound call handled by a call flow, carrying the caller location, the user the call was connected to and the link to a recorded voicemail [#82](https://github.com/iLert/ilert-go/pull/82)
- `GetCallFlowSessionsInput.State` is a single value rather than a slice, even though the API takes a repeatable `states` parameter: it documents a maximum of one entry and does not reject more, it silently answers with an empty list, so a slice would only invite a filter that never matches [#82](https://github.com/iLert/ilert-go/pull/82)
- `GetCallFlowSessionData` returns a `map[string]any`. The keys are whatever the nodes of the call flow collected during the call, for example a pin or a gathered answer, and the API documents no fixed schema for them [#82](https://github.com/iLert/ilert-go/pull/82)

## 09.09.2026, Version 3.25.0

- add `PurchaseSeat` to `CreateUserInput`, mapping to the `purchase-seat` query parameter of `POST /users`. The API then buys a license for the account instead of validating its license quota, which charges the account, prorated for the rest of the billing period. The purchase is unconditional, the API does not check whether a free seat is available first, so the field is only sent when it is set explicitly; the account also needs an active paid subscription and admin seat purchase enabled or the API rejects the request [#80](https://github.com/iLert/ilert-go/pull/80)
- add a `Bool` pointer helper alongside `String`, `Int64` and `Int`, so the `*bool` input fields (`PurchaseSeat`, `SendNoInvitation`, `AbortOnGaps`, `ExcludeOverrides`) can be set without hand-rolling a pointer [#80](https://github.com/iLert/ilert-go/pull/80)
- add `TelemetrySource` with the full set of operations behind `/api/telemetry-sources`: `CreateTelemetrySource`, `GetTelemetrySource`, `GetTelemetrySources`, `SearchTelemetrySource`, `UpdateTelemetrySource`, `DeleteTelemetrySource`, `RotateTelemetrySourceIntegrationKey` and `GetTelemetrySourceStats`, along with `TelemetrySourceType`, `TelemetrySourceStatus` and `TelemetrySourceInclude`. `Teams` is only part of a response when `TelemetrySourceInclude.Teams` is requested, the same way the heartbeat monitor handles `integrationUrl` [#81](https://github.com/iLert/ilert-go/pull/81)
- add `Labels`, `IconUrl`, `Links`, `PublicStatus` and `Dependencies` to `Service`, and the `ServiceLink` and `ServiceDependency` types. `Links`, `PublicStatus` and `Dependencies` are only part of a response when requested through the new `ServiceInclude.Links`, `ServiceInclude.PublicStatus` and `ServiceInclude.Dependencies` [#81](https://github.com/iLert/ilert-go/pull/81)
- add `GetServiceDependencies`, `GetServiceDependency`, `CreateServiceDependency`, `SetServiceDependencies` and `DeleteServiceDependency`. Service dependencies are not writable through the service create and update payloads, they have their own endpoints and their own edge id [#81](https://github.com/iLert/ilert-go/pull/81)
- add `ManagedBy`, returned on services, service dependencies and telemetry sources for entities managed outside of the ilert web app [#81](https://github.com/iLert/ilert-go/pull/81)
- `TelemetrySource.Labels` carries the reserved `ilert.com/discovered-by` key that the API stamps onto every source from its name. The API documents it as read-only derived metadata that clients should omit when sending labels back; the SDK returns it as-is, callers are expected to drop it from their own writes [#81](https://github.com/iLert/ilert-go/pull/81)
- add `ServiceDependency.Type` with `ServiceDependencyType` (`HARD`, `SOFT`). The field is absent from the published OpenAPI spec but the API validates it as an enum, defaults it to `HARD` and returns it on every read, so without it a `SOFT` dependency could neither be created nor read back [#81](https://github.com/iLert/ilert-go/pull/81)
- add `Include` to `SearchServiceInput`, so a service looked up by name can request `links`, `publicStatus` and the other optional properties the endpoint already accepted [#81](https://github.com/iLert/ilert-go/pull/81)
- `ServiceDependency.InvalidAfter` is documented as read-only. The spec marks it writable, but the API ignores it on both POST and PUT in every date format tried and always returns null (verified against the API on 09.09.2026) [#81](https://github.com/iLert/ilert-go/pull/81)
- verified against the API on 09.09.2026: `Service.Labels` and `Service.Teams` are left untouched when absent from an update and cleared by an explicit empty value, while `Service.Links` and `Service.IconUrl` are cleared by absence. The pointer types above are what let a caller tell those two behaviours apart [#81](https://github.com/iLert/ilert-go/pull/81)
- `Service.Labels`, `Service.Links` and `TelemetrySource.Labels`/`TelemetrySource.Teams` are pointer-typed, so a `nil` disappears from the payload and leaves the value untouched while a pointer to an empty map or slice clears it. Without the pointer these fields would either be undroppable, sending `null` on every write of a service whose links or labels are maintained in the web app, or undroppable in the other direction, unable to express "remove them all" — the two halves of the bug fixed for `Teams` in 3.23.1 and 3.24.0 [#81](https://github.com/iLert/ilert-go/pull/81)

## 17.08.2026, Version 3.24.0

- add `LinkTextTemplate` to alert source `LinkTemplate`. The API superseded the plain `text` display name with the templatable `linkTextTemplate` and no longer returns `text` for link templates that use it, so those link templates previously read back with an empty `Text`. `Text` is kept and still accepted by the API as the legacy fallback, but is now deprecated; at least one of the two must be set or the API rejects the request [#77](https://github.com/iLert/ilert-go/pull/77)
- add `NONE` to `SupportStatus` and `SupportStatusAll`. The API accepts and returns it for support hour exceptions that suspend support entirely, but it was missing from the SDK, so callers validating against `SupportStatusAll` rejected exceptions the API itself had created [#78](https://github.com/iLert/ilert-go/pull/78)
- **Source-compatibility note:** `CallFlow.Teams` and `EventFlow.Teams` change type from `[]TeamShort` to `*[]TeamShort`, matching `AlertAction.Teams`. Both endpoints clear the teams on an explicit `null` as well as on an empty array, so the field has to disappear from the payload entirely to mean "leave untouched", which a bare slice cannot express once it is able to marshal an empty array. Callers assigning a slice need to take its address; callers reading teams back through `CallFlowOutput`/`EventFlowOutput` are unaffected. [#79](https://github.com/iLert/ilert-go/pull/79)
- fix `Teams` never being able to clear the teams of a call flow, escalation policy, event flow, heartbeat monitor, incident template, schedule or support hour, the same bug fixed for `AlertSource.Teams` in 3.23.1: the field was tagged `omitempty`, so an empty slice was dropped from the payload and the API left the existing teams in place. The tag is now `json:"teams"` on the five endpoints that ignore a `null`, and a pointer on the two that do not, so an empty slice marshals to `"teams":[]` on all of them. Callers that relied on a `nil` `Teams` meaning "leave untouched" are unaffected. [#79](https://github.com/iLert/ilert-go/pull/79)
- `DeploymentPipeline.Teams`, `Metric.Teams` and `MetricDataSource.Teams` are left tagged `omitempty` on purpose: those endpoints replace the teams with an empty list when the field is absent, so a `nil` slice already clears them [#79](https://github.com/iLert/ilert-go/pull/79)

## 03.08.2026, Version 3.23.1

- fix `AlertSource.Teams` never being able to clear an alert source's teams: the field was tagged `omitempty`, so an empty slice was dropped from the payload and the API left the existing teams in place (it only clears them on an explicit empty array; an omitted or `null` field is a no-op). The tag is now `json:"teams"` so an empty slice marshals to `"teams":[]`. Callers that relied on a `nil` `Teams` meaning "leave untouched" are unaffected, since `nil` still marshals to `null`, which the API ignores. [#76](https://github.com/iLert/ilert-go/pull/76)

## 22.07.2026, Version 3.23.0

- **Source-compatibility note:** the output `CompanyID` field on `AlertActionOutputParams` and `ConnectionOutputParams` changes type from `int64` to `string` (see the Autotask fix below). This is source-breaking for code referencing those fields as `int64`, but it ships in a minor release because the fields never unmarshalled successfully before, so no working caller could depend on the `int64` form. [#73](https://github.com/iLert/ilert-go/pull/73)
- add documented ServiceNow (`closeCode`, `assignmentGroup`, `ownerGroup`, `service`, `serviceOffering`, `contactType`) and Autotask (`noteType`, `notePublish`, `status`) alert action params, service `alias` and call flow VOICEMAIL `disableTranscription` [#73](https://github.com/iLert/ilert-go/pull/73)
- add `VIEWER` to `UserRole` and `TeamMemberRoles` [#73](https://github.com/iLert/ilert-go/pull/73)
- fix reading Autotask alert actions and connections: `companyId`/`queueId` are returned by the API as JSON strings and previously failed to unmarshal; `queueId` now tolerates both encodings, and the output `companyId` is typed `string` to match its API contract and the create/update params (it never unmarshalled successfully before) [#73](https://github.com/iLert/ilert-go/pull/73)

## 08.06.2026, Version 3.22.0

- add `servicesTemplate` (dynamic services mapping), default `services` and `autoCreateServices` to alert source [#70](https://github.com/iLert/ilert-go/pull/70)
- add `acceptAlertOnAnswer` field to call flow CREATE_ALERT node metadata [#71](https://github.com/iLert/ilert-go/pull/71)

## 05.06.2026, Version 3.21.0

- add event flow integration CRUD [#67](https://github.com/iLert/ilert-go/pull/67)
- add setup status to alert source [#68](https://github.com/iLert/ilert-go/pull/68)
- add severityTemplate (dynamic severity mapping) and default severity to alert source [#69](https://github.com/iLert/ilert-go/pull/69)
- distinguish error causes instead of the opaque `An error occurred`: non-JSON error responses now report status, `Server`, request-id and a body snippet, and transport failures are classified (timeout / DNS / TLS / connection)
- detect intermediary blocks (WAF / proxy / load balancer): a non-JSON `403`/`503` is treated as a transient upstream block and retried, while a genuine JSON `4xx` (e.g. invalid credentials) now fails fast instead of being retried until timeout
- classify `404`/`400` responses by status code even when the body is not JSON, so `*NotFoundAPIError` / `*BadRequestAPIError` callers keep working
- keep transient `409`/`423`/`425` responses retryable (concurrent edit / eventual consistency)
- add `ILERT_DEBUG` (parsed with `strconv.ParseBool`) and a `WithDebug` option to enable full request/response tracing; the `Authorization` header is masked in the debug output

## 02.06.2026, Version 3.20.0

- add `AddAlertSourceToAlertAction` and `RemoveAlertSourceFromAlertAction` methods for non-destructive alert-source attachment [#66](https://github.com/iLert/ilert-go/pull/66)

## 22.04.2026, Version 3.19.0

- add reroute param for alert action [#65](https://github.com/iLert/ilert-go/pull/65)

## 18.03.2026, Version 3.18.1

- add groups to status page [#64](https://github.com/iLert/ilert-go/pull/64)

## 13.03.2026, Version 3.18.0

- add teams to escalation rule in escalation policy [#63](https://github.com/iLert/ilert-go/pull/63)
- add custom http headers for alert action [#62](https://github.com/iLert/ilert-go/pull/62)

## 11.03.2026, Version 3.17.0

- add event flows [#61](https://github.com/iLert/ilert-go/pull/61)

## 06.03.2026, Version 3.16.0

- add holiday exceptions for support hours [#60](https://github.com/iLert/ilert-go/pull/60)
- add new call flow node type [#59](https://github.com/iLert/ilert-go/pull/59)

## 24.02.2026, Version 3.15.2

- fix alert source active field not propagating to API when set to false [#58](https://github.com/iLert/ilert-go/pull/58)

## 06.01.2026, Version 3.15.1

- add missing integration type for new heartbeat alert sources [#57](https://github.com/iLert/ilert-go/pull/57)
  - deprecate legacy heartbeat integration type

## 01.10.2025, Version 3.15.0

- add logs and comments to events [#56](https://github.com/iLert/ilert-go/pull/56)

## 03.09.2025, Version 3.14.0

- add new integration types [#55](https://github.com/iLert/ilert-go/pull/55)

## 17.06.2025, Version 3.13.0

- add call flows [#52](https://github.com/iLert/ilert-go/pull/52)

## 01.07.2025, Version 3.12.3

- fix type of `labels` in Event [#54](https://github.com/iLert/ilert-go/pull/54)

## 01.07.2025, Version 3.12.2

- add new `labels` fields [#53](https://github.com/iLert/ilert-go/pull/53)

## 06.06.2025, Version 3.12.1

- change heartbeat monitor search to always return integration url [#51](https://github.com/iLert/ilert-go/pull/51)

## 24.04.2025, Version 3.12.0

- new alert source fields [#50](https://github.com/iLert/ilert-go/pull/50)
  - add new heartbeat monitor resource
  - deprecate legacy email and heartbeat fields
  - add new email integration type

## 08.04.2025, Version 3.11.2

- fix typo in json mapping for send notification field in incident template resource [#49](https://github.com/iLert/ilert-go/pull/49)

## 29.11.2024, Version 3.11.1

- add type GitLab for deployment pipeline [#48](https://github.com/iLert/ilert-go/pull/48)

## 07.11.2024, Version 3.11.0

- add new resource deployment pipeline [#47](https://github.com/iLert/ilert-go/pull/47)

## 01.10.2024, Version 3.10.1

- fix to ensure backwards compatibility when using conditions field [#46](https://github.com/iLert/ilert-go/pull/46)

## 01.10.2024, Version 3.10.0

- add conditions field to alert action [#45](https://github.com/iLert/ilert-go/pull/45)

## 16.09.2024, Version 3.9.1

- add additional body template fields [#44](https://github.com/iLert/ilert-go/pull/44)

## 22.08.2024, Version 3.9.0

- add new api resources/fields pt.1 [#43](https://github.com/iLert/ilert-go/pull/43)
  - alert action
    - deprecate `delaySec` in favor of more specific `escalationEndedDelaySec` and `notResolvedDelaySec`
    - new trigger type `AlertNotResolved`
    - new alert action type `SlackWebhook`
  - alert source
    - new alert grouping type `intelligentGrouping`
      - add field `scoreThreshold`
    - add event filter
    - add includes for POST and PUT API calls
  - status page
    - add email login via `emailWhitelist`
    - add `announcement` fields
    - add `metrics`

## 09.05.2024, Version 3.8.1

- add region to user [#41](https://github.com/iLert/ilert-go/pull/41)

## 06.05.2024, Version 3.8.0

- add send-no-invitation option to user create api [#40](https://github.com/iLert/ilert-go/pull/40)

## 06.05.2024, Version 3.7.1

- readd removed connector and alert action for microsoft teams simple webhook [#39](https://github.com/iLert/ilert-go/pull/39)

## 25.04.2024, Version 3.7.0

- remove connectors and alert actions deprecated via api in [#38](https://github.com/iLert/ilert-go/pull/38)
  - adds support for alert actions and connectors previously missing

## 20.02.2024, Version 3.6.1

- fix backwards compatibility with alert actions v2 changes [#37](https://github.com/iLert/ilert-go/pull/37)
  - ensures existing scripts using one alert source with no team explicitly set to use legacy api without breaking

## 01.02.2024, Version 3.6.0

- apply alert actions v2 changes in [#29](https://github.com/iLert/ilert-go/pull/29)
  - add alertSources and teams fields, deprecate alertSourceIds

## 12.01.2024, Version 3.5.0

- add Telegram as alert action type in [#36](https://github.com/iLert/ilert-go/pull/36)

## 05.01.2024, Version 3.4.1

- replace `ThemeMode` field with `Appearance` for status page resource in [#35](https://github.com/iLert/ilert-go/pull/35)

## 03.01.2024, Version 3.4.0

- deprecate uptime monitors in [#32](https://github.com/iLert/ilert-go/pull/32)
- add new resource support hours in [#33](https://github.com/iLert/ilert-go/pull/33)
- add new status page fields in [#34](https://github.com/iLert/ilert-go/pull/34)

## 12.12.2023, Version 3.3.0

- add link templates and priority template to alert source resource in [#31](https://github.com/iLert/ilert-go/pull/31)

## 13.11.2023, Version 3.2.0

- add new trigger type `alert-escalation-ended` and new field `delaySec` to alert action resource in [#30](https://github.com/iLert/ilert-go/pull/30)

## 09.10.2023, Version 3.1.0

- add new fields `delayMin` and `routingKey` to escalation policy resource in [#26](https://github.com/iLert/ilert-go/pull/26)
- add templates and alert grouping to alert source resource in [#27](https://github.com/iLert/ilert-go/pull/27)
- add new trigger types to alert action resource in [#28](https://github.com/iLert/ilert-go/pull/28)

## 02.05.2023, Version 3.0.2

- add missing field `accountWideView` to status page resource in [#25](https://github.com/iLert/ilert-go/pull/25)

## 13.03.2023, Version 3.0.1

- add missing field `integrationKey` to metric resource in [#24](https://github.com/iLert/ilert-go/pull/24)

# 08.03.2023, Version 3.0.0 - API user preference migration: see [migration changes](https://docs.ilert.com/rest-api/api-version-history/api-user-preference-migration-2023#migrating-ilert-go-and-or-terraform) for a detailed migration guide

- removed notification settings fields from user resource
- add user contacts
  - email
  - phone number
- add user notification preferences
  - alert (alert creation)
  - duty (on-call)
  - subscription (subscriber to incident, service, status page)
  - update (alert update changes)

## 17.01.2023, Version 2.6.0

- add metrics
- add metric data sources
- add series

## 13.01.2023, Version 2.5.1

- fix missing json params in status page group

## 12.01.2023, Version 2.5.0

- add status page groups
- add status page structure for groups

## 11.01.2023, Version 2.4.0

- add pagination for alert actions
- add pagination for alert sources
- add pagination for connectors
- add pagination for escalation policies
- add pagination for schedules
- add pagination for teams
- add pagination for uptime monitors
- add pagination for users
- enforce pagination for alerts
- enforce pagination for automation rules
- enforce pagination for incident templates
- enforce pagination for incidents
- enforce pagination for services
- enforce pagination for status pages

## 28.11.2022, Version 2.3.3

- fix typo in dingtalk alert action type

## 25.11.2022, Version 2.3.2

- add alert action alert filter

## 24.11.2022, Version 2.3.1

- add missing connector types for Terraform provider

## 21.11.2022, Version 2.3.0

- deprecate automation rule
- add automation rule as connector type under alert action
- add status page ip filter
- add dingtalk as an alert action / connector

## 17.11.2022, Version 2.2.3

- add dingtalk alert action and connector support

## 08.09.2022, Version 2.2.2

- add fields for multiple responders in escalation rule (escalation policy)

## 06.09.2022, Version 2.2.1

- fix alert action search method
- fix connector search method
- change user search

## 04.09.2022, Version 2.2.0

- add search by name for all entities

## 30.08.2022, Version 2.1.1

- add various validation lists to schedule

## 26.08.2022, Version 2.1.0

- add schedules

## 12.07.2022, Version 2.0.5

- another fix for alert source support hours check

## 12.07.2022, Version 2.0.4

- fix alert source support hours check

## 12.07.2022, Version 2.0.3

- fix error codes on create resources

## 08.07.2022, Version 2.0.2

- add various lists
- fix alert source creation
- add deprecated hints
- fix user alert notification type list

## 04.07.2022, Version 2.0.1

- fix internal version

## 30.06.2022, Version 2.0.0 - API Version upgrade

- add automation rules
- add incident templates
- add services
- add statuspages
- migrating API v1 to versionless
  - rename incident v1 to alert and update fields
  - add incident
  - renaming connection to alert action, therefore deprecating connection
  - update alert source fields
  - update event fields
  - update uptime monitor fields
  - update user fields
- update examples

## 16.04.2022, Version 1.6.5

- add not_found error types

## 16.04.2022, Version 1.6.4

- fix connector types

## 13.04.2022, Version 1.6.3

- add retryable errors

## 18.01.2022, Version 1.6.2

- add new alert source types

## 18.01.2022, Version 1.6.1

- fix ssl uptime monitor check params

## 18.01.2022, Version 1.6.0

- add more uptime monitor check params

## 14.04.2021, Version 1.5.1

- add auto raise incidents prop to support hours

## 13.04.2021, Version 1.5.0

- add proxy option to the client

## 09.04.2021, Version 1.4.1

- fix connection output types

## 08.04.2021, Version 1.4.0

- return generic api error for each resource output if an api error occurred
- add new alert source types
- add new connector types
- add new connection types

## 07.04.2021, Version 1.3.1

- add default retry option to the client

## 07.04.2021, Version 1.3.0

- add retry exponential backoff option
- upgrade to golang 1.6

## 12.03.2021, Version 1.2.2

- fix team visibility

## 12.03.2021, Version 1.2.1

- add team member role list

## 23.02.2021, Version 1.2.0

- add teams
- add url option for create event
- add autotask types

## 09.11.2020, Version 1.1.3

- add integration url to alert source definition

## 08.11.2020, Version 1.1.2

- add jira alert source type

## 03.11.2020, Version 1.1.1

- add all connector types list

## 02.11.2020, Version 1.1.0

- add connections
- add connectors
- add application default environment variables
- remove type property from escalation rule

## 20.10.2020, Version 1.0.2, 1.0.3, 1.0.4, 1.0.5, 1.0.6, 1.0.7, 1.0.8, 1.0.9

- fix alert source type definition
- fix incident type definition
- fix uptime monitor type definition
- fix user type definition
- fix escalation policy type definition
- add auto resolution timeout option to alert source

## 19.10.2020, Version 1.0.0, 1.0.1

- add user agent option for tools like terraform
- add events
- add users
- add alert sources
- add escalation policies
- add schedules
- add numbers
- add uptime monitors
- add incidents
- add heartbeats
