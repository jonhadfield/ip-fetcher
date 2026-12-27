# ip-fetcher

[![Go Reference](https://pkg.go.dev/badge/github.com/jonhadfield/ip-fetcher.svg)](https://pkg.go.dev/github.com/jonhadfield/ip-fetcher)
[![Tests](https://github.com/jonhadfield/ip-fetcher/actions/workflows/test.yml/badge.svg)](https://github.com/jonhadfield/ip-fetcher/actions/workflows/test.yml)
[![Coverage](https://sonarcloud.io/api/project_badges/measure?project=jonhadfield_ip-fetcher&metric=coverage)](https://sonarcloud.io/summary/new_code?id=jonhadfield_ip-fetcher)
[![Go Report Card](https://goreportcard.com/badge/github.com/jonhadfield/ip-fetcher)](https://goreportcard.com/report/github.com/jonhadfield/ip-fetcher)
[![Latest release](https://img.shields.io/github/v/release/jonhadfield/ip-fetcher)](https://github.com/jonhadfield/ip-fetcher/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

## about

ip-fetcher is a go library and cli used to retrieve public ip prefixes from cloud
platforms, CDNs, crawler bots, monitoring services and threat intelligence feeds.
Please raise an issue if you have any issues or suggestions for new providers.

To look up which of these sources an address belongs to, and to enrich it with
threat ratings, see [ipscout](https://github.com/jonhadfield/ipscout).

![ip-fetcher retrieving prefixes for Cloudflare, Anthropic's crawlers, Googlebot and AWS](docs/screenshot.png)

## supported providers

101 sources:

| Category | Providers |
| --- | --- |
| **Cloud & hosting** | [Alibaba](https://www.alibabacloud.com) · [AWS](https://aws.amazon.com/) · [Contabo](https://contabo.com/) · [DigitalOcean](https://www.digitalocean.com/) · [Fly.io](https://fly.io/) · [GCP](https://cloud.google.com/) · [Hetzner](https://www.hetzner.com) · [Huawei Cloud](https://www.huaweicloud.com/) · [IBM Cloud](https://www.ibm.com/cloud) · [Leaseweb](https://www.leaseweb.com/) · [Linode](https://www.linode.com) · [M247](https://www.m247.com/) · [Microsoft Azure](https://azure.microsoft.com) · [Oracle Cloud Infrastructure](https://www.oracle.com/cloud/) · [OVHcloud](https://www.ovhcloud.com) · [Render](https://render.com/) · [Scaleway](https://www.scaleway.com/) · [Tencent Cloud](https://www.tencentcloud.com/) · [Vultr](https://www.vultr.com) |
| **CDN & edge** | [Akamai](https://www.akamai.com) · [Bunny.net](https://bunny.net/) · [CacheFly](https://www.cachefly.com/) · [CDN77](https://www.cdn77.com/) · [Cloudflare](https://www.cloudflare.com/) · [Fastly](https://www.fastly.com/) · [Gcore CDN](https://gcore.com/) · [Imperva](https://www.imperva.com) · [QUIC.cloud](https://www.quic.cloud/) · [Zscaler](https://www.zscaler.com) |
| **Crawler bots** | [AhrefsBot](https://api.ahrefs.com/v3/public/crawler-ip-ranges) · [Amazonbot](https://developer.amazon.com/amazonbot) (Amazonbot, Amzn-SearchBot, Amzn-User) · [Anthropic Crawler Bots](https://claude.com/crawling/bots.json) (ClaudeBot, Claude-User, Claude-SearchBot) · [Applebot](https://support.apple.com/en-us/119829) · [Bingbot](https://www.bing.com/webmasters/help/which-crawlers-does-bing-use-8c184ec0) · [Common Crawl CCBot](https://commoncrawl.org/ccbot) · [DuckDuckBot](https://duckduckgo.com/duckduckbot) · [Googlebot](https://developers.google.com/search/docs/crawling-indexing/googlebot) · [Google Special Crawlers](https://developers.google.com/search/docs/crawling-indexing/verifying-googlebot) · [Google User-Triggered Agents](https://developers.google.com/search/docs/crawling-indexing/verifying-googlebot) · [Google User-Triggered Fetchers](https://developers.google.com/search/docs/crawling-indexing/verifying-googlebot) · [Google User-Triggered Fetchers (Google)](https://developers.google.com/search/docs/crawling-indexing/verifying-googlebot) · [OpenAI Bots](https://platform.openai.com/docs/bots) (GPTBot, OAI-SearchBot, ChatGPT-User, OAI-AdsBot)[^stale] · [PerplexityBot](https://www.perplexity.com/perplexitybot.json)[^stale] |
| **Uptime & monitoring** | [Better Stack](https://betterstack.com/docs/uptime/ip-addresses/) · [Checkly](https://www.checklyhq.com/docs/monitoring/allowlisting/) · [Datadog](https://docs.datadoghq.com/api/latest/ip-ranges/) · [Grafana Synthetic Monitoring](https://grafana.com/docs/grafana-cloud/testing/synthetic-monitoring/create-checks/public-probes/) · [HetrixTools](https://docs.hetrixtools.com/uptime-monitoring-ip-addresses/) · [New Relic Synthetics](https://docs.newrelic.com/docs/synthetics/synthetic-monitoring/administration/synthetic-public-minion-ips/) · [NodePing](https://nodeping.com/FAQ) · [Oh Dear](https://ohdear.app/docs/faq/what-ips-does-oh-dear-monitor-from) · [Pingdom](https://www.pingdom.com/) · [Sentry Uptime](https://docs.sentry.io/security-legal-pii/security/ip-ranges/) · [Site24x7](https://www.site24x7.com/multi-location-web-site-monitoring.html) · [StatusCake](https://www.statuscake.com/) · [updown.io](https://updown.io/api) · [UptimeRobot](https://uptimerobot.com/help/locations/) · [Uptrends](https://www.uptrends.com/support/kb/account/ip-addresses-for-whitelisting) |
| **Vulnerability scanners** | [Cortex Xpanse](https://cortex-docs.paloaltonetworks.com/cortex-xpanse/reference/scanning-activity) · [Detectify](https://docs.detectify.com/network-setup/scanner-ip-addresses) · [Intruder](https://help.intruder.io/en/articles/1635683-what-ips-do-i-need-to-add-to-my-allowlist) · [Invicti](https://docs.invicti.com/ip/trustlist-us) · [OneTrust](https://my.onetrust.com/s/article/UUID-21f6bff2-1b12-8c67-e8b0-d852e36f37af) · [Qualys](https://docs.qualys.com/en/vm/latest/help/external_scanner_ips.htm)[^qualys] · [Rapid7 InsightAppSec](https://docs.rapid7.com/insightappsec/allowlist-cloud-engine-ips/) · [Tenable Cloud Scanners](https://docs.tenable.com/vulnerability-management/Content/Settings/Sensors/CloudSensors.htm)[^stale] |
| **Threat intelligence** | [abuse.ch Feodo Tracker](https://feodotracker.abuse.ch/blocklist/) · [abuse.ch ThreatFox](https://threatfox.abuse.ch/) · [AbuseIPDB](https://www.abuseipdb.com/) · [Binary Defense](https://www.binarydefense.com/) · [Blocklist.de](https://www.blocklist.de/en/index.html) · [CINS Army List](https://cinsscore.com/) · [DShield](https://www.dshield.org/) · [Emerging Threats](https://rules.emergingthreats.net/blockrules/) · [GreenSnow](https://greensnow.co/) · [IPsum](https://github.com/stamparm/ipsum) · [Spamhaus DROP](https://www.spamhaus.org/blocklists/do-not-route-or-peer/) · [Spamhaus ASN-DROP](https://www.spamhaus.org/blocklists/do-not-route-or-peer/) · [StopForumSpam](https://www.stopforumspam.com/) · [Team Cymru Bogons](https://www.team-cymru.com/bogon-reference) |
| **Anonymising networks** | [AirVPN](https://airvpn.org/) · [iCloud Private Relay](https://support.apple.com/en-us/HT212614) · [IVPN](https://www.ivpn.net/) · [Mullvad](https://mullvad.net/en/servers) · [Surfshark](https://surfshark.com/) · [Tor Exit Nodes](https://check.torproject.org/) · [X4BNet VPN](https://github.com/X4BNet/lists_vpn) |
| **Other services** | [Atlassian](https://ip-ranges.atlassian.com/) · [CircleCI](https://circleci.com/docs/ip-ranges/) · [GitHub](https://www.github.com) · [GitLab](https://docs.gitlab.com/ee/user/gitlab_com/#ip-range) · [Google](https://www.google.com/) · [Intercom](https://developers.intercom.com/docs/build-an-integration/learn-more/ip-allowlisting) · [MaxMind GeoIP](https://www.maxmind.com) · [Microsoft 365](https://learn.microsoft.com/en-us/microsoft-365/enterprise/microsoft-365-ip-web-service) · [Okta](https://help.okta.com/en-us/content/topics/security/ip-address-allow-listing.htm) · [Salesforce](https://ip-ranges.salesforce.com/ip-ranges.json) · [Stripe](https://docs.stripe.com/ips) · [Telegram](https://core.telegram.org/resources/cidr.txt) · [Zoom](https://support.zoom.com/hc/en/article?id=zm_kb&sysparm_article=KB0060548) |

Plus a **Custom URL** source, for any list not covered above.

[^stale]: These feeds are still served and still parse, but their publishers
have not regenerated them recently. As of 2026-10-10 the `creationTime` in the
OpenAI OAI-SearchBot document was still 2026-01-02 (ChatGPT-User was
2026-10-07, GPTBot 2026-09-22, OAI-AdsBot 2026-05-12) and PerplexityBot's was
still 2025-02-07, and Tenable's `createDate` was still 2026-03-31 — a much
shorter gap than the crawler feeds, and a scanner list changes less often, but
still worth a look before relying on it. The prefixes may no longer reflect
the addresses those services use, so treat them with caution when
allowlisting. Each provider carries the value if you want to check it
yourself: `Doc.CreationTime`, or `Doc.CreateDate` for Tenable.


### provider notes

| Provider | Description |
| --- | --- |
| **Cortex Xpanse** | Internet-wide exposure scanning ranges published by Palo Alto Networks. Use to classify or allowlist Xpanse probes in firewalls and SIEM. |
| **HetrixTools** | Uptime monitoring probe addresses published as a plain IP list (also resolvable via `ips.hetrixtools.com`). Use when allowlisting HetrixTools checks through a firewall. |
| **Intruder** | Vulnerability scanner CIDRs from Intruder's allowlist docs (UK/US range plus regional scan locations). |
| **Invicti** | Cloud scanner and related trustlist addresses from Invicti's US and EU docs (DAST / PCI ASV traffic to your targets). |
| **NodePing** | Probe addresses from NodePing's hostname/IP list (`pinghosts.txt`; also available via DNS on `probes.nodeping.com`). Covers their global check locations. |
| **Oh Dear** | Uptime monitoring probe addresses from Oh Dear's published `used-ips` list (IPv4 and IPv6). |
| **OneTrust** | Cookie / web scanner egress prefixes from OneTrust's published `webscanner-ips.txt` list (documented under hosting locations). |
| **Qualys** | Prefixes announced by Qualys, Inc. (**AS27385**), including the well known `64.39.x` and `69.67.x` blocks. Qualys does not publish one public scanner allowlist — the SOC ranges under Help → About are account-specific — so this feed answers “is this IP in Qualys-owned space?” rather than enumerating every platform SOC scanner. |
| **Rapid7 InsightAppSec** | Cloud engine IPs by region from Rapid7's InsightAppSec allowlist docs. Required when a WAF would otherwise block DAST scan traffic. |
| **ThreatFox** | Recent malware C2 ip:port indicators from abuse.ch. File exports need a free Auth-Key from [auth.abuse.ch](https://auth.abuse.ch/); set `THREATFOX_API_KEY` before fetching. |

[^qualys]: Built from prefixes announced by AS27385 via RIPE Stat, not from a Qualys-published scanner file. A match means the address is Qualys-owned; a miss does not rule out a Qualys scan from a platform SOC listed only in your account.

## CLI

### install

On macOS and linux, using [homebrew](https://brew.sh):

```bash
brew install jonhadfield/tap/ip-fetcher
```

On macOS you can also use the signed installer:

```bash
curl -fLO https://github.com/jonhadfield/ip-fetcher/releases/latest/download/ip-fetcher_macos.pkg
sudo installer -pkg ip-fetcher_macos.pkg -target /
```

That puts `ip-fetcher` in `/usr/local/bin`. The package is notarized with a
stapled ticket, so it installs with no Gatekeeper warning and nothing needs
clearing afterwards. Double-clicking the `.pkg` works too.

Otherwise, download the latest release [here](https://github.com/jonhadfield/ip-fetcher/releases) and then install:

```bash
install <ip-fetcher binary> /usr/local/bin/ip-fetcher
```
_use: `sudo install` if on linux_

On macOS, a binary downloaded through a browser is quarantined, and Gatekeeper
will refuse to run it. The darwin binaries are signed and notarized, but a
notarization ticket cannot be stapled into a bare executable, so macOS cannot
verify it offline. Homebrew and the `.pkg` above both handle this; if you took
a tarball instead, clear the flag manually:

```bash
xattr -d com.apple.quarantine /usr/local/bin/ip-fetcher
```

### run

```
ip-fetcher <provider> <options>
```

Use `ip-fetcher --help` to list the providers, and `ip-fetcher <provider> --help`
for a provider's options.

#### common options

| option | description |
| ------ | ----------- |
| `--stdout`, `-s` | write the prefixes to stdout |
| `--Path`, `-p` | write the prefixes to this path; if it is an existing directory then a provider specific default filename is used |
| `--format`, `-f` | output format, on the nine providers that offer it: `json` (default), `yaml`, `lines`, `csv` |
| `--lines` | newline separated prefixes, where offered |
| `--aggregate` | with `--lines`, set to `exact` (no holes) or `cover` (may fill holes) to reduce the prefix list |

At least one of `--stdout` and `--Path` must be given.

`--aggregate` only applies to newline separated prefix output (`--lines` or
`--format lines`). `exact` keeps the same address coverage; `cover` can include
addresses the provider did not list. Upstream JSON/CSV documents are never
aggregated, including those published to cloud-ips.

`--format` is offered by nine providers: atlassian, bunny, cdn77, datadog,
fastly, gcp, geoip, imperva and stripe. `--lines` is offered by every provider
except abuseipdb, akamai, cloudflare, geoip, github and url. Run
`ip-fetcher <provider> --help` to see what a given provider takes.

#### examples

```bash
# output aws prefixes to the console
ip-fetcher aws --stdout

# save gcp prefixes to a file
ip-fetcher gcp --Path prefixes.json

# write cloudflare's ipv4 prefixes to a directory, using the default filename
ip-fetcher cloudflare -4 --Path /tmp

# newline separated prefixes
ip-fetcher fastly --format lines --stdout

# aggregate hole-free siblings in the lines output
ip-fetcher aws --lines --aggregate exact --stdout

# read prefixes from one or more arbitrary URLs
ip-fetcher url --stdout https://example.com/ips.txt

# providers requiring credentials
ip-fetcher abuseipdb --key <api key> --confidence 90 --stdout
ip-fetcher geoip --key <license key> --Path /tmp --format mmdb
```

#### publish

`ip-fetcher publish` fetches a subset of the providers above (those wired into
`publisher/`) and commits the results, plus a generated README, to a git
repository. It is configured with:

| environment variable | description |
| -------------------- | ----------- |
| `GITHUB_PUBLISH_URL` | the repository to publish to |
| `GITHUB_TOKEN` | a token with write access to that repository |

#### logging

Set `PREFIX_FETCHER_LOG` to change log verbosity, e.g.
`PREFIX_FETCHER_LOG=debug ip-fetcher aws --stdout`.

## API

The following example uses the GCP (Google Cloud Platform) provider.

### installation
```
go get github.com/jonhadfield/ip-fetcher/providers/gcp
```
### basic usage
```
package main

import (
    "fmt"
    "github.com/jonhadfield/ip-fetcher/providers/gcp"
)

func main() {
    g := gcp.New()         // initialise client
    doc, err := g.Fetch()  // fetch prefixes document
    if err != nil {
        panic(err)
    }

    for _, p := range doc.IPv6Prefixes {
        fmt.Printf("%s %s %s\n", p.IPv6Prefix.String(), p.Service, p.Scope)
    }
}
```
