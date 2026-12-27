<p align="center">
  <img width="250" alt="tsk logo" src="https://user-images.githubusercontent.com/40446720/185574124-28e9e2b4-bdfc-4aa8-aaed-c82d91576a97.png" />
</p>
<h1 align="center"> tsk </h1>
<p align="center">
  <b>tsk is a terminal task management app with an emphasis on simplicity, efficiency and ease of use</b>
</p>
<p align="center">
<a href="https://github.com/kakengloh/tsk/actions/workflows/build.yml"><img src="https://github.com/kakengloh/tsk/actions/workflows/build.yml/badge.svg" /></a> <a href="https://goreportcard.com/report/github.com/kakengloh/tsk"><img src="https://goreportcard.com/badge/github.com/kakengloh/tsk" /></a> <a href="https://github.com/kakengloh/tsk"><img src="https://img.shields.io/github/go-mod/go-version/kakengloh/tsk.svg" /></a>
</p>

<br>

## Description

`tsk` allows you to create and manage your tasks efficiently your terminal, so that you can dump your mouse 🖱️

## Why

Shiny task management web apps often have tons of unnecessary features causing UI glitches which impact our UX 😵‍💫 <br> The huge JS chunks loading and network calls on every smallest action causing feedback delay and it is annoying ⌛

Personal task management should be as simple as possible, let's build a snappy cli app that doesn't get in our way ✌️

## Features

- Simple and concise commands ✅
- Works without internet connection ✅
- Data stored locally - powered by [BoltDB](https://github.com/etcd-io/bbolt) ✅
- Task due reminder via desktop notification ✅

See [todo](#todo)

## Installation

### Homebrew
```bash
brew tap kakengloh/tsk
brew install tsk
```

### Go

```bash
# Go 1.16+
go install github.com/kakengloh/tsk@latest

# Go < 1.16
GO111MODULE=on go get github.com/kakengloh/tsk
```

> Ensure that `$GOPATH/bin` is in your `PATH`

### Shell completion

Shell completion is supported on `bash`, `zsh`, `fish`, `powershell`

To enable it, run `tsk completion {YOUR_SHELL} -h` and follow the steps

### Executables

See [releases](https://github.com/kakengloh/tsk/releases)

## Example

### Create a new task

```bash
tsk new 'make coffee'
```

<img width="600" alt="tsk new output" src="https://user-images.githubusercontent.com/40446720/186668426-a5908430-c1db-4529-9206-6033571cff85.png">

### Share a feature across repositories

Build this branch with `go build -o build/tsk .` and use that binary for every
participant. The upstream release does not include these commands. Share one
task ID across the repositories involved in a feature. Each executor owns one
repo, including the test repo. Advisors can follow requests across tasks.

All participants must use the same local database. By default this is
`~/.local/share/tsk/bolt.db`. To isolate a team, set `XDG_DATA_HOME` to the same
absolute directory in each session. The database is independent of the working
directory.

For a new database, the first task and message both have ID 1. Otherwise use
the IDs returned by `new` and `msg`.

```bash
tsk new 'Export invoices as CSV'

# Set TSK_AGENT_ID once per session, or use --as for a single command.
export TSK_AGENT_ID=api
tsk msg 1 'Which delimiter should we export?' --kind question --to astra,opus
tsk inbox --as astra -f json
tsk msg 1 'The importer expects commas.' --as astra --kind finding --reply-to 1
tsk msg 1 'Include a quoted comma in the fixture.' --as opus --kind idea --to tests

# With one code repo, address tests. Add web for a second code repo.
tsk msg 1 'Use commas to match the importer.' --kind decision --to tests,web
tsk inbox --as tests -f json
tsk thread 1 --kind decision -f json
tsk thread 1
```

- A message belongs to one task. Kinds are `message` (default), `question`,
  `idea`, `finding` and `decision`. Use `--kind` on either reader to filter.
- `--to` adds a message to named inboxes. Without it, a reply goes to the
  parent author and a new post appears only in the thread. Names are
  case-sensitive labels, defaulting to `human`. Everyone with database access
  can read the thread. Names do not enforce permissions or repo ownership.
- Check `inbox` and `thread` at task checkpoints. They never mark messages read
  or wake agents. Save the last processed message ID per query and pass
  `--after ID` to get newer entries. IDs increase across all tasks in a database.
- `-f json` returns the saved object for `msg` and an array for the readers,
  including `[]` when empty. Use `task_id` and `id` to reply.
- Existing notes and `ls -f json` stay separate. Marking a task done keeps its
  conversation. Removing the task deletes its conversation and inbox entries.

### Hand off a task without replaying the thread

Use the task for status, knowledge for current agreements, and the thread for
discussion. A decision in the thread is a proposal until recorded in knowledge.
Ask a targeted question whenever ambiguity would change the work.

```bash
export TSK_AGENT_ID=api
tsk know set 1 api.delimiter comma --expect 0 --ref msg:2
tsk know set 1 api.schema --ref api/openapi.yaml
tsk know ls 1 --key api.delimiter --history
tsk resolve 1 --ref api.delimiter
tsk context 1 --json
```

- Writes to knowledge and resolutions require an explicit actor via the environment or
  `--as`. Labels are self-declared. Even a message attributed to human cannot grant approval.
- Creating a key defaults to `--expect 0`. To edit, pass the **key revision**
  returned by `know ls`. A stale write exits 3. With `--json`, stderr contains
  the current record. Reconcile before retrying. Previous revisions remain accessible.
- A reply alone leaves the question open. Resolve by global message ID. The
  resolution and optional reference remain visible in the thread.
- At startup, before handoff and before completion, read `context`. It returns
  a single snapshot of status, current facts and open questions. `next_revision`
  identifies the database snapshot, independent of the thread cursor. There is
  no incremental context mode. For values above 512 bytes, the snapshot reports
  `value_bytes` instead. Fetch the full value with `tsk know ls 1 --key KEY`.
- Use `--json` or `-f json` for these commands. Deleting a task deletes its
  knowledge and resolution history. Keep permanent decisions in source control.

### Require independent verification before completion

Use `share` once on an open task to opt in. Each code repo has a single label
that doubles as its executor name. The code owner setting up the team coordinates
the task. The independent test repo has its own label. Choose the repo list
before sharing. The roster is fixed for that task. Other tasks keep plain `tsk done`.

Example for task 1 with an API and a test repository in sibling directories.
Use the same database and version of this CLI in every session.

```bash
# API executor, in the API repo
tsk share 1 --repos api --tester tests --as api
tsk submit 1 "$(git rev-parse HEAD)" --as api

# Test executor, in the tests repo
tsk context 1 --json
api=$(git -C ../api rev-parse HEAD)
suite=$(git rev-parse HEAD)
# Run the suite against those exact checkouts. Record the observed result.
tsk verify 1 pass --tested "api=$api" --suite "$suite" --report reports/81.json --as tests

# Feature coordinator
tsk evidence 1 --json
tsk done 1 --verified --as api
```

For two code repos use `--repos api,web`. The web executor also runs
`submit` as `web`. The tester supplies both tested revisions with
`--tested "api=$api,web=$web"`. Use full Git commit IDs. Record a failing
run with `verify 1 fail` and the same evidence flags. The CLI records reports
without running tests or inspecting checkouts.

- `context` shows pending, pass, fail or stale, the current submissions and
  the most recent report. `evidence` lists the full report history until task deletion.
- To replace a submission, use `submit 1 NEW_SHA --expect OLD_SHA --as api`.
  Even returning to a previously tested revision requires fresh verification.
  Stale or incomplete reports are rejected. Only the latest accepted result counts.
- The coordinator closes a shared task only after a matching pass. Plain
  `done` and `mod -s done` cannot bypass the check. Reopen with `doing`
  before changing completed work. Reopening invalidates the old pass.
- Keep the revision fields authoritative. A note or a knowledge key saying
  “passed” cannot close a task. Anyone with database access can choose a
  name or change data. Use external controls for permissions and trusted CI.

### Create a new task with status, priority and due

```bash
tsk new 'feed my cat' -s doing -p high -d 1h
```

<img width="600" alt="tsk new with options output" src="https://user-images.githubusercontent.com/40446720/186668696-6ba2e1b3-d2d2-4db9-953b-ac706876f365.png">

### List tasks

```bash
tsk ls
```

<img width="600" alt="tsk ls output" src="https://user-images.githubusercontent.com/40446720/186668844-d73e83dd-e334-403c-b59e-e8410984c994.png">

### List tasks with filters (status, priority, due)

```bash
tsk ls -s doing -p high -d 1h
```

<img width="600" alt="tsk ls with filters output" src="https://user-images.githubusercontent.com/40446720/186668966-12b472d3-b38e-449c-b1ad-eec70c86ac42.png">

### List tasks with a keyword

```bash
tsk ls cat
```

<img width="600" alt="tsk ls with keyword output" src="https://user-images.githubusercontent.com/40446720/186669061-d20d7a1a-7c75-4225-a0e3-f450dbb193af.png">

### List tasks as JSON

```bash
tsk ls -f json
```

<img width="250" alt="tsk ls json format output" src="https://user-images.githubusercontent.com/40446720/186669184-f25cb05d-6625-41db-ac87-3e12b2c03ae0.png">

### View tasks in a Kanban board

```bash
tsk board
```

<img width="400" alt="tsk board output" src="https://user-images.githubusercontent.com/40446720/186669288-670f387c-0da8-42cd-a348-502c50853d4c.png">

### Mark task(s) as todo

```bash
tsk todo 2
```

<img width="250" alt="tsk todo output" src="https://user-images.githubusercontent.com/40446720/186669381-e5bde5b1-84bd-4cf8-9721-564739930b1e.png">

### Mark task(s) as doing

```bash
tsk doing 2
```

<img width="250" alt="tsk doing output" src="https://user-images.githubusercontent.com/40446720/186669448-5eedb3d0-af4b-4074-a42a-d9daf387571c.png">

### Mark task(s) as done

```bash
tsk done 2
```

<img width="250" alt="tsk done output" src="https://user-images.githubusercontent.com/40446720/186669471-7ab542ad-ce34-495d-b5cc-8aeb36d086d9.png">

### Modify an existing task

```bash
tsk mod 2 -s todo -p low
```

<img width="600" alt="tsk mod output" src="https://user-images.githubusercontent.com/40446720/186669548-1be2b856-5f2a-4e34-8788-bbfdf15f58a9.png">

### Add note(s) on a task

```bash
tsk note 2 'it still hungry' 'meow...'
```

<img width="600" alt="tsk note output" src="https://user-images.githubusercontent.com/40446720/186669611-8a7c67aa-ac04-479d-b1c3-46fd2829d24c.png">

### Remove task(s)

```bash
tsk rm 1
```

### Start task reminder

```bash
tsk reminder start
```

### Stop task reminder

```bash
tsk reminder stop
```

### Set task reminder time

```bash
# Notify on 1 minute, 15 minute and 1 hour before task due
tsk reminder time 1m 15m 1h
```

### Clean your data

```bash
tsk clean
```

## Todo

- [x] Task due
- [x] Due reminder (via desktop notification)

## Contributing

We welcome all feature requests and pull requests! 🙋

---

<p>
  <a href="https://www.buymeacoffee.com/kakengloh" target="_blank"><img src="https://cdn.buymeacoffee.com/buttons/v2/default-yellow.png" alt="Buy Me A Coffee" style="height: 54px !important;width: 217px !important;" ></a>
  <a href="https://www.producthunt.com/posts/tsk?utm_source=badge-featured&utm_medium=badge&utm_souce=badge-tsk" target="_blank"><img src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=357125&theme=light" alt="tsk - Organize&#0032;tasks&#0032;right&#0032;in&#0032;your&#0032;terminal | Product Hunt" style="width: 250px; height: 54px;" width="250" height="54" /></a>
</p>
