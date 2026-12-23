<p align="center">
  <a href="https://www.ilert.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/iLert/ilert-go/HEAD/.github/assets/ilert-logo-dark-mode.svg">
      <img alt="ilert" src="https://raw.githubusercontent.com/iLert/ilert-go/HEAD/.github/assets/ilert-logo.svg" width="160">
    </picture>
  </a>
</p>

<h1 align="center">ilert Go client</h1>

<p align="center">
  The official Go client for the ilert REST API.
</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/iLert/ilert-go/v4"><img alt="Go reference" src="https://pkg.go.dev/badge/github.com/iLert/ilert-go/v4.svg"></a>
  <a href="https://github.com/iLert/ilert-go/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/iLert/ilert-go?sort=semver"></a>
  <a href="https://github.com/iLert/ilert-go/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/iLert/ilert-go/actions/workflows/ci.yml/badge.svg?branch=master"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/iLert/ilert-go"></a>
  <a href="LICENSE"><img alt="License: Apache-2.0" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="https://pkg.go.dev/github.com/iLert/ilert-go/v4">API documentation</a> ·
  <a href="https://docs.ilert.com/developer-docs/rest-api/api-reference">ilert API reference</a> ·
  <a href="CONTRIBUTING.md">Contributing</a>
</p>

---

ilert-go sends events to ilert alert sources, pings heartbeats, writes metric series, and manages the resources of an ilert account, among them alerts, incidents, services, status pages, schedules, escalation policies and users. The [ilert Terraform provider](https://github.com/iLert/terraform-provider-ilert) is built on it.

## Requirements

- Go 1.26 or later (see [Versioning](#versioning)).
- An ilert API key for the REST API calls. Sending events, pinging heartbeats and writing metric series only need the integration key of the alert source or metric.

## Install

```sh
go get github.com/iLert/ilert-go/v4
```

## Quick start

The example opens a real alert, so use an alert source whose escalation policy notifies no one.

```go
package main

import (
	"fmt"
	"log"

	"github.com/iLert/ilert-go/v4"
)

func main() {
	client := ilert.NewClient(ilert.WithAPIToken("your-api-key")) // the key without "Bearer "

	// Open an alert on an API alert source.
	event := &ilert.Event{
		APIKey:    "your-integration-key",
		EventType: ilert.EventTypes.Alert,
		Summary:   "Host srv/mail01 is CRITICAL",
		AlertKey:  "srv/mail01", // later events with it go to this open alert
	}
	if _, err := client.CreateEvent(&ilert.CreateEventInput{Event: event}); err != nil {
		log.Fatal(err)
	}

	// Resolve it with an event with the same alert key.
	event.EventType = ilert.EventTypes.Resolve
	if _, err := client.CreateEvent(&ilert.CreateEventInput{Event: event}); err != nil {
		log.Fatal(err)
	}

	// List the pending alerts through the REST API, which needs the API key.
	result, err := client.GetAlerts(&ilert.GetAlertsInput{
		States: []*string{ilert.String(ilert.AlertStatuses.Pending)},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, alert := range result.Alerts {
		fmt.Println(alert.ID, alert.Summary)
	}
}
```

[`examples/`](examples) has a program for most resources. Set your keys in its code, and run it with `go run ./examples/<name>`.

## Configuration

`ilert.NewClient` takes these options. An option replaces the value of its environment variables.

| Option | Environment variables | Default | Description |
| --- | --- | --- | --- |
| `WithAPIToken(key)` | `ILERT_API_TOKEN` | none | API key, without the `Bearer ` prefix that the value copied from ilert starts with. |
| `WithBasicAuth(organization, username, password)` | `ILERT_ORGANIZATION`, `ILERT_USERNAME`, `ILERT_PASSWORD` | none | Legacy Basic authentication. Do not set it together with an API key. |
| `WithAPIEndpoint(url)` | `ILERT_ENDPOINT` | `https://api.ilert.com` | Base URL of the ilert API. |
| `WithRetry(count, wait, maxWait)` | | `4`, `1s`, `5s` | How often a failed request is sent again, and the shortest and longest wait before that. See [Errors and retries](#errors-and-retries). |
| `WithProxy(url)` | `HTTPS_PROXY`, `NO_PROXY` | none | HTTP proxy, for example `http://proxyserver:8888`. |
| `WithUserAgent(agent)` | | `ilert-go/<version>` | `User-Agent` header. |
| `WithDebug(true)` | `ILERT_DEBUG` | off | Logs every request and response to stderr. See [Debugging](#debugging). |
| `WithEarlyAccess(apis...)` | | none | Opts in to early access APIs. See [Early access](#early-access). |

Every attempt of a request times out after 30 seconds.

## Usage

### Heartbeats

```go
package main

import (
	"log"

	"github.com/iLert/ilert-go/v4"
)

func main() {
	client := ilert.NewClient()

	_, err := client.PingHeartbeat(&ilert.PingHeartbeatInput{
		APIKey: ilert.String("your-integration-key"),
		Method: ilert.String(ilert.HeartbeatMethods.HEAD),
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

This pings a heartbeat alert source, at `https://api.ilert.com/api/heartbeats/<key>`. [Heartbeat monitors](https://docs.ilert.com/alerting/heartbeat-monitoring) are pinged at another URL, `https://beat.ilert.com/api/pings/<key>`, which `PingHeartbeat` does not use.

### Errors and retries

A request is sent again after a connection error or timeout, after the status 409, 423, 425, 429 or 5xx, and after a 403 that did not come from ilert but from a proxy or firewall in between. This includes requests that create something, so if only the response was lost, ilert may carry them out twice. `WithRetry(0, 0, 0)` turns retries off.

If the last attempt fails too, or the response has an error status that is not retried, the operation returns one of these errors:

| Type | Returned for |
| --- | --- |
| `*NotFoundAPIError` | Status 404. |
| `*BadRequestAPIError` | Status 400. |
| `*RetryableAPIError` | A status that is retried, see above. |
| `*GenericAPIError` | Any other error status, for example 401, or 403 from ilert. |

They have the `Status`, `Code` and `Message` of the response. When there is no response, the error is the one of `net/http`, so that `errors.Is` and `errors.As` find for example `context.DeadlineExceeded` or a `*net.OpError` in it.

```go
package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/iLert/ilert-go/v4"
)

func main() {
	client := ilert.NewClient(ilert.WithAPIToken("your-api-key"))

	result, err := client.GetAlert(&ilert.GetAlertInput{AlertID: ilert.Int64(123)})
	var notFound *ilert.NotFoundAPIError
	if errors.As(err, &notFound) {
		log.Fatal("there is no alert 123")
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Alert.Summary)
}
```

### Debugging

`WithDebug(true)` or `ILERT_DEBUG=true` logs the URL, headers and body of every request and response to stderr. The `Authorization` header is replaced by `[REDACTED]`, and so is the integration key that an event, heartbeat or metric series is sent with. Everything else is logged as it is, including integration keys in responses, for example of `GetAlertSource`, so keep such logs private.

The integration key is also replaced in the errors that ilert-go returns, and in the log lines of failed attempts. In a custom event URL (`CreateEventInput.URL`), every part after the host with 16 or more characters is replaced, as it can be a key.

### Early access

Some APIs of ilert are in [early access](https://docs.ilert.com/developer-docs/rest-api/api-reference/introduction/early-access): actions, agents and credentials. They may change or be removed, even in a minor version of ilert-go, so a client has to opt in to each one it uses, by its path under `/api/beta`: `"actions"` for `/api/beta/actions`, `"agents"` for `/api/beta/agents` and `"credentials"` for `/api/beta/credentials`. Without the opt-in, their operations fail with an `EarlyAccessDisabledError` before anything is sent.

```go
package main

import (
	"fmt"
	"log"

	"github.com/iLert/ilert-go/v4"
)

func main() {
	client := ilert.NewClient(
		ilert.WithAPIToken("your-api-key"),
		ilert.WithEarlyAccess("actions", "agents", "credentials"),
	)

	result, err := client.GetAgents(&ilert.GetAgentsInput{})
	if err != nil {
		log.Fatal(err)
	}
	for _, agent := range result.Agents {
		fmt.Println(agent.ID, agent.Name)
	}
}
```

The name of an API that leaves early access stays accepted by `WithEarlyAccess`, without effect, so code that opts in to it keeps working.

## Versioning

Releases follow [semantic versioning](https://semver.org), except for the APIs in [early access](#early-access), and are made by the release workflow in this repository, after the tests pass. [CHANGELOG.md](CHANGELOG.md) lists the changes.

The minimum Go version is the older of the two that the [Go team supports](https://go.dev/doc/devel/release#policy). CI tests both.

Older major versions stay available:

| Version | Description | Command |
| --- | --- | --- |
| >= 4.0.0 | Incidents split into operational incidents and status updates - [changes](CHANGELOG.md) | `go get github.com/iLert/ilert-go/v4` |
| 3.0.0 - 3.26.0 | API user preference migration - [changes](https://docs.ilert.com/developer-docs/api-version-history/api-user-preference-migration-2023) | `go get github.com/iLert/ilert-go/v3` |
| 2.0.0 - 2.6.0 | API versionless - [changes](https://docs.ilert.com/developer-docs/api-version-history#renaming-incidents-to-alerts) | `go get github.com/iLert/ilert-go/v2` |
| 1.0.0 - 1.6.5 | API v1 - basic legacy resources | `go get github.com/iLert/ilert-go` |

## Contributing

Bug reports, feature requests and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for how to build and test the module, and the [Code of Conduct](CODE_OF_CONDUCT.md).

## Support

- **Bugs and feature requests**: [GitHub issues](https://github.com/iLert/ilert-go/issues/new/choose).
- **ilert customers**: [support@ilert.com](mailto:support@ilert.com), see [contact options](https://docs.ilert.com/knowledge-base/contact).
- **Security vulnerabilities**: please report them privately, as described in [SECURITY.md](SECURITY.md).

## License

Licensed under the [Apache License, Version 2.0](LICENSE).

Unless you explicitly state otherwise, any contribution intentionally submitted for inclusion in ilert-go by you, as defined in the Apache-2.0 license, shall be licensed as above, without any additional terms or conditions.
