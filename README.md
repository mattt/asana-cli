# asana

A minimal CLI for [Asana](https://asana.com),
built for automation and fast human workflows.

## Install

You can build from source and install it with these commands (requires Go 1.25 or later):

```shell
make
sudo make install
```

## Authentication

Store a Personal Access Token (PAT) in macOS Keychain:

```bash
asana auth login --token "$ASANA_PAT"
```

Non-secret config is stored in TOML:

- macOS default: `~/Library/Application Support/asana/config.toml`
- `XDG_CONFIG_HOME` is respected when set

`auth login` onboarding behavior:

- If your account has exactly one workspace, it is saved automatically as the default workspace.
- If your account has multiple workspaces and you are in an interactive terminal, you can pick one immediately.
- In non-interactive mode, login succeeds without prompting and you can configure later.

Set default workspace explicitly (GID or exact name):

```bash
asana auth login --token "$ASANA_PAT" --default-workspace "<workspace-gid-or-name>"
```

Check auth status:

```bash
asana auth status
```

Remove stored credentials:

```bash
asana auth logout
```

Token precedence is:

1. `ASANA_PAT` environment variable
2. macOS Keychain token

## Task Commands

List tasks:

```bash
asana tasks list --workspace "<workspace-gid-or-name>"
```

List tasks in a specific project:

```bash
asana tasks list --project <project-gid>
```

`tasks list` workspace resolution order:

1. `--workspace <gid-or-name>`
2. Configured `default_workspace_gid`
3. Single accessible workspace
4. My Tasks fallback

`asana tasks` is a shortcut for `asana tasks list`.

View one task:

```bash
asana tasks view <task-gid-or-url>
```

Create a task:

```bash
asana tasks create --name "Draft spec" --workspace "<workspace-gid-or-name>"
```

Edit a task:

```bash
asana tasks edit <task-gid-or-url> --name "Updated title" --completed false
```

Add a comment:

```bash
asana tasks comment <task-gid-or-url> --body "LGTM"
```

Open task in browser:

```bash
asana tasks view <task-gid-or-url> --web
```

Set due date:

```bash
asana tasks set-due <task-gid> --due-on 2026-04-10
```

Complete a task:

```bash
asana tasks complete <task-gid>
```

Search tasks:

```bash
asana tasks search --query "dashboard" --workspace "<workspace-gid-or-name>"
```

## Workspace Commands

List workspaces:

```bash
asana workspaces list
```

View one workspace:

```bash
asana workspaces view <workspace-gid-or-url>
```

Set default workspace for commands that use config fallback:

```bash
asana workspaces set-default "<workspace-gid-or-name>"
```

## Project Commands

List projects in a workspace:

```bash
asana projects list --workspace "<workspace-gid-or-name>"
```

By default, archived projects are hidden. Include them when needed:

```bash
asana projects list --workspace "<workspace-gid-or-name>" --archived
```

Limit and search projects by name:

```bash
asana projects list --limit 20 --search "card"
```

List projects using configured default workspace:

```bash
asana projects list
```

`asana projects` is a shortcut for `asana projects list`.

View one project:

```bash
asana projects view <project-gid-or-url>
```

Open project in browser:

```bash
asana projects view <project-gid-or-url> --web
```

## Section Commands

List sections in a project:

```bash
asana sections list --project <project-gid-or-url>
```

## Output

Default output is text. Use JSON when needed:

```bash
asana --json="*" tasks list --workspace "<workspace-gid-or-name>"
```

Select specific JSON fields (gh-style):

```bash
asana --json=gid,name,completed tasks list --workspace "<workspace-gid-or-name>"
```

Text output now includes scope context for list commands and prints explicit empty-result messages (for example, `No tasks found in My Tasks.`). Failures still return non-zero exit status.

## URL Shortcut

You can pass an Asana URL directly to the root command:

```bash
asana "https://app.asana.com/1/<workspace-gid>/project/<project-gid>/task/<task-gid>"
```

This automatically detects the resource type and renders the matching view command. Add `--web` to open that URL in your browser.

## License

This project is available under the MIT license.
See the LICENSE file for more info.
