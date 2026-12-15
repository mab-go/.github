# mab-go

Go packages and tools, built when a good one didn't exist yet.

The org name is a Go import path workaround (`github.com/matthewaburton/...` is a lot of
characters), but the work here is real.

## The register

Each repository is a sheet, numbered in the order it joined the register. A number is
given once and never reused.

<!-- begin register: written by cmd/profile from register.json -->
| Sheet | Repository | For | Release | Lines of Go |
| ---: | --- | --- | --- | ---: |
| 01 | [nmea](https://github.com/mab-go/nmea) | Parses the NMEA 0183 sentences that GPS receivers send: checks their checksums and decodes the six sent by default (GGA, GLL, GSA, GSV, RMC, and VTG) into typed Go values. | archived at [v1.0.0](https://github.com/mab-go/nmea/releases/tag/v1.0.0) | 8,802 |
| 02 | [opt](https://github.com/mab-go/opt) | Optional types for Go, from 2018. | archived | 2,267 |
| 03 | [xmind-mcp](https://github.com/mab-go/xmind-mcp) | An unofficial MCP server that lets AI clients read and edit XMind mind maps on disk, and refuses a save it can't make safely. | [v0.2.1](https://github.com/mab-go/xmind-mcp/releases/tag/v0.2.1) | 19,306 |
| 04 | [sheets-mcp](https://github.com/mab-go/sheets-mcp) | An unofficial MCP server that gives AI clients read and write access to Google Sheets, answering in TOON to cut the tokens a model reads. | [v0.1.3](https://github.com/mab-go/sheets-mcp/releases/tag/v0.1.3) | 4,619 |
| 05 | [golem](https://github.com/mab-go/golem) | An experiment in which an AI plays Minecraft as a co-op survival partner: an agent that perceives, thinks, acts, and remembers. | [v0.2.0](https://github.com/mab-go/golem/releases/tag/v0.2.0) | 26,952 |
| 06 | [trello-mcp](https://github.com/mab-go/trello-mcp) | An unofficial MCP server that gives AI clients access to Trello boards, lists, and cards, so that an agent can keep a board up to date. | [v0.1.4](https://github.com/mab-go/trello-mcp/releases/tag/v0.1.4) | 10,056 |
| 07 | [logging](https://github.com/mab-go/logging) | Structured logging on the standard library's slog, with typed events that give each kind of record a stable name to filter on, and no dependencies. | [v0.2.0](https://github.com/mab-go/logging/releases/tag/v0.2.0) | 2,032 |
| 08 | [pinax](https://github.com/mab-go/pinax) | Draws a repository's banner, social preview, and mark as SVG, on a drafting sheet with a title block. | [v0.1.1](https://github.com/mab-go/pinax/releases/tag/v0.1.1) | 3,022 |
<!-- end register -->

Lines of Go count every line of every `.go` file on the default branch, tests included,
leaving out `vendor` and `testdata` directories.
Callimachus's *Pinakes* (the plural of *pinax*, a tablet), the lists of the authors and
works in the Library of Alexandria, gave a work's length in lines; this register keeps the
habit.

## What's next

The work now is on three projects, none public yet, so none has a sheet in the
register:

- **Kerando**, a way to build Go services in which every outside need of a use case is
  one named function, taught to coding agents as a skill, with tools that check the
  shape holds.
- **Mundology**, in which a coding agent interviews the developer about the business
  before the application is built, and records what it learns as a graph of the business
  that a person confirms.
- **Proxenos**, which bridges MCP and the [Agent Client Protocol](https://agentclientprotocol.com)
  (ACP), so that one AI coding agent can consult another as a peer, for second opinions,
  reviews, and design questions.

Kerando and Mundology are described at [mattburton.dev](https://mattburton.dev/notes/).

## How this page is kept

Each day, a workflow in [this repository](https://github.com/mab-go/.github) brings
`profile/register.json` up to date from GitHub and rewrites the register above. It
commits only when something has changed. Everything else on this page is written by
hand, as is each repository's line on what it is for; a new repository appears in the
register once its line is written, and until then the daily run fails as a reminder.

<sub>[Matt Burton](https://github.com/matthewaburton) · [mattburton.dev](https://mattburton.dev/)</sub>
