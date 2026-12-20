# ward

Hierarchical secrets manager.

`ward` organises secrets the way your infrastructure is already organised — in layers. A root file defines shared config. Environment files add or override specifics. There is no duplication, no syncing, no drift.

```
.ward/vault/
  secrets.ward                      ← shared: name, region, base config
  staging.ward                      ← staging: database_url, redis_url
  production.ward                   ← production: database_url, redis_url
```

```sh
ward exec myapp:environments.staging -- your-app
# DATABASE_URL=postgres://staging.acme.internal/app
# NAME=sector 1 override
# REDIS_URL=redis://staging.acme.internal:6379
```

---

## How it works

Each `.ward` file is an encrypted YAML document. `ward` discovers all files under your configured vaults, determines which are ancestors of your target, merges them from least to most specific, and exposes the result as env vars.

**File types:** ward recognises three kinds of `.ward` files: encrypted structured files (`secrets.ward`), encrypted raw file-secrets (`sa.json.ward`), and plaintext structured files (`config.plain.ward`). `.ward` files must be encrypted — use `.plain.ward` for public, plaintext config.

**Ancestry is determined by content structure, not file path.** A file is an ancestor if its map-branch structure is compatible with the target's — meaning it covers the same root key and doesn't declare conflicting branches.

**Leaf files override ancestors.** If `secrets.ward` sets `name: acme` and `staging.ward` sets `name: acme staging`, the merged result is `acme staging`, tracked back to `staging.ward`.

**Same-level conflicts are errors.** If two files at the same specificity level define the same key, `ward` refuses to merge and tells you exactly where each definition lives.

```
found 2 conflicts — cannot merge:

conflict: cannot merge key "database_url" — defined in multiple files at the same level:
  → .ward/vault/conflict_a.ward:5
    database_url: postgres://conflict-a.internal/app
  → .ward/vault/conflict_b.ward:5
    database_url: postgres://conflict-b.internal/app

  to resolve:
    1. remove the key from one of the files
    2. move it to a common ancestor if shared across environments
```

---

## Requirements

- macOS 12 (Monterey) or later
- Linux (amd64 or arm64)

## Installation

**macOS (Homebrew)**

```sh
brew tap br4zz4/tap
brew install --cask ward
```

Shell completions are installed automatically by the Homebrew cask.

**asdf**

```sh
asdf plugin add ward https://github.com/br4zz4/asdf-ward
asdf install ward latest
asdf set -u ward latest   # writes ~/.tool-versions (asdf 0.16+; replaces 'asdf global')
```

**Go**

```sh
go install github.com/br4zz4/ward/cmd/ward@latest
```

**From source**

```sh
git clone https://github.com/br4zz4/ward
cd ward
go build -o ~/.local/bin/ward ./cmd/ward
```

### Shell completion

The Homebrew cask ships completions; every other install method needs one command:

```sh
ward install completion          # detects your shell from $SHELL
ward install completion zsh      # or bash / fish
```

It writes `_ward` into a writable zsh `fpath` directory (`site-functions`), or into
`~/.zfunc` with the `fpath` line to add when no standard directory is writable.
Bash and fish install into their user completion directories, which are loaded
automatically. Use `--output <path>` to choose the destination, or `--stdout` to let
a package manager place the script itself.

- zsh: `~/.zfunc/_ward` (or `<prefix>/share/zsh/site-functions/_ward`)
- bash: `~/.local/share/bash-completion/completions/ward`
- fish: `~/.config/fish/completions/ward.fish`

Re-run the command after upgrading ward so new commands and flags complete.

---

## Quick start

```sh
# Initialise a new project
ward init

# Edit a secrets file — asks which vault and file
ward edit

# Create a new secrets file
ward new staging

# Create a file in a specific path
ward new ./.shared/ward/vaults/shared/staging

# Show the merged tree with origins
ward tree

# Show the env vars that would be injected
ward secrets myapp:environments.staging

# Inject and run
ward exec myapp:environments.staging -- env | grep DATABASE
```

---

## Commands

### `ward init`

Initialise ward in the current directory. Creates `.ward/config.yaml`, generates a `.ward/<project>::default.key` encryption key, and creates an initial `.ward/vaults/<project>::default/secrets.ward`.

Prints the `WARD_KEY_<PROJECT>_DEFAULT` token to copy to CI or a secrets manager.

### Sub-vaults (`myfish::restricted`)

Keep production apart from the rest of a project with a second vault that has its own key: `ward vault add myfish::restricted`, then `ward get myfish::restricted:secrets.production.KEY`. `myfish` and `myfish::default` are the same vault, and `myfish:` never includes the restricted one. `ward rotate-key <vault>` rotates one vault's key. See [Sub-vaults](docs/configuration.md#sub-vaults).

### `ward vault add <name> [path]`

Register a vault. The path defaults to `.ward/vaults/<name>`. When the path has no `.ward` files yet, ward generates `.ward/<name>.key` (gitignored), creates the directory with an encrypted `secrets.ward` rooted at `<name>:` and prints the `WARD_KEY_<NAME>=ward-…` token for CI; when it already holds `.ward` files the vault is only registered. Names follow `<namespace>` or `<namespace>::<name>` (one level), e.g. `ward vault add myfish::restricted`.

### `ward vault list`

List the configured vaults and their paths.

### `ward rotate-key [vault]`

Rotate an encryption key and re-encrypt its files. With a vault (`ward rotate-key myfish::restricted`) only that vault's key file is rotated and only its files are re-encrypted; the old key is backed up to `<keyfile>.bkp-<timestamp>` (gitignored) and the new `WARD_KEY_…=ward-…` token is printed for CI. The vault's key must live in a key file (not only in an env var) and must not be shared with another vault. Without a vault it rotates the project's single key, and fails listing the vaults when the project has several distinct keys.

### `ward new <name>`

Create a new encrypted `.ward` file and open it in `$EDITOR`.

- Bare name: `ward new staging` → `.ward/vault/staging.ward`
- Slash path: `ward new infra/prod` → `infra/prod.ward` (relative to CWD)
- Dot-slash: `ward new ./.shared/vault/staging` → `.shared/vault/staging.ward`

If the file is outside the existing vaults, it is automatically added to `.ward/config.yaml`.

### `ward edit [vault] [file|scope]`

Decrypt a `.ward` file, open it in `$EDITOR`, re-encrypt on save. There are four
ways to say which file you mean — when something is left out, ward asks instead
of guessing. A prompt is skipped whenever only one candidate exists.

```sh
# Interactive — asks which vault, then which file
ward edit

# Vault given — asks which file inside it
ward edit myapp

# Vault and file — opens directly
ward edit myapp environments/staging

# Scope notation — the same [vault:]secret-path used by every other command
ward edit myapp:environments.staging
```

The file argument is flexible: `environments/staging`, `environments.staging`
and `environments/staging.ward` all name the same file, and a bare
`staging` works when it is unambiguous within the vault. Naming a directory
(`ward edit myapp environments`) lists the files beneath it to choose from.

A plain filesystem path still works on its own (`ward edit .ward/vaults/myapp/environments/staging.ward`),
as does a bare filename found anywhere in the vaults (`ward edit staging`).

**Precedence for a single argument.** With one argument, ward tries the
interpretations in this order and takes the first that resolves:

1. an existing filesystem path
2. a configured **vault** name
3. a **filename** found anywhere in the vaults
4. a **scope** (`[vault:]secret-path`)

A vault name is deliberately matched before a filename, so `ward edit myapp`
always means the vault. If a vault and a file share a name — vault `myapp` and
a `myapp.ward` file — the vault wins and the file needs an unambiguous
spelling:

```sh
ward edit myapp            # the vault: asks which file inside it
ward edit myapp.ward       # the file, by its full filename
ward edit myapp <file>     # also unambiguous: vault + file
```

> Scope notation reads the encrypted contents to find where a secret-path is
> defined, so it needs a usable key for that vault. The `<vault> <file>` form
> resolves purely by path and works even when the key is missing.

### `ward secrets [scope...] [--prefixed]`

Print the env vars that would be injected by `exec`. Values are masked; pass
`--show-values` for full values (`--json` always prints full values). Conflict
snippets in error output (`inspect`, `exec`, ...) are masked too.
(Formerly `ward envs`, which still works as a deprecated alias but prints a
warning.)

A **scope** is `[vault:]secret-path`. It can be passed positionally, via
`-s/--scope`, or via `--vault <vault> --secret <secret-path>`. A qualified
scope (`myapp:environments.staging`) restricts the read to one vault; an
unqualified scope (`environments.staging`) overlays that secret-path across
every vault that has it. A plain dot never identifies a vault — use the `vault:`
prefix. Multiple scopes are unioned.

```sh
# Without a scope — flat leaf names, all vaults merged
ward secrets
# DATABASE_URL  = postgres://staging.acme.internal/app
# REDIS_URL     = redis://staging.acme.internal:6379

# With a scope — scoped to that secret-path, names relative to its level
ward secrets myapp:environments.staging
# NAME          = sector 1 override
# DATABASE_URL  = postgres://staging.acme.internal/app

# Qualified to a single vault, or unioning several scopes
ward secrets myapp:environments.staging
ward secrets myapp:environments.staging shared:environments.staging

# Full path names with --prefixed
ward secrets --prefixed
# MYAPP_DATABASE_URL  = postgres://staging.acme.internal/app
# MYAPP_REDIS_URL     = redis://staging.acme.internal:6379

# Machine-readable output for apps and scripts
ward --raw secrets --json myapp:environments.staging
# { "DATABASE_URL": "postgres://staging.acme.internal/app", ... }
```

`--json` prints a JSON object keyed by env var name with untruncated values
(though `--raw` still controls OTP handling). `ward get --json` returns
`{"path","value"}` for a single leaf. Both are refused in AI mode, where secret
values are never exposed. In AI mode `ward get` refuses at the `strict` level
and prints a masked value (`tok_…a9f2 (51 chars)`) at the `masked` level, the
default; set `ai_mode: strict` in `.ward/config.yaml` to keep the strict
behaviour. See [AI mode](docs/configuration.md#ai-mode).

### `ward exec [scope...] -- <command>`

Merge secrets and inject as env vars, then run a command.

A **scope** is `[vault:]secret-path`, passed positionally, via `-s/--scope`, or
via `--vault/--secret`. A qualified scope targets one vault; an unqualified one
overlays the secret-path across all vaults that have it. Multiple scopes are
unioned.

```sh
ward exec myapp:environments.staging -- rails server
ward exec myapp:environments.staging -- env | grep DATABASE

# Overlay: union myapp:environments.staging + shared:environments.staging
ward exec environments.staging -- deploy

# Restrict to a single vault
ward exec myapp:environments.staging -- deploy

# Union of several explicit scopes
ward exec myapp:environments.staging shared:environments.staging -- deploy
```

### `ward tree [scope...]`

Print the merged tree with source file and line for each value. Values are
masked (first/last characters and length); pass `--show-values` to print them in
full. In AI mode values stay hidden and the flag is ignored.
(Formerly `ward view`, which still works but is deprecated.)

Accepts a **scope** (`[vault:]secret-path`) positionally, via `-s/--scope`, or
via `--vault/--secret`. A qualified scope shows one vault; an unqualified one
overlays the secret-path across all vaults that have it.

```sh
ward tree myapp:environments.staging
ward tree shared:environments.staging
```

```
myapp:
  name: acme                                                ← .ward/vault/secrets.ward:2
  staging:
    database_url: postgres://staging.acme.internal/app     ← .ward/vault/staging.ward:4
    redis_url:    redis://staging.acme.internal:6379        ← .ward/vault/staging.ward:5

● active  ● overrides
```

### `ward get <scope>`

Print the merged value at a **scope** (`[vault:]secret-path`), passed
positionally, via `-s/--scope`, or via `--vault/--secret`.

`get` returns a single value. With a `vault:` qualifier it reads only that
vault. Without one, it does a single lookup across all vaults: if the
secret-path exists in exactly one vault it is returned; if it exists in more
than one, `ward` reports an ambiguity error (qualify it to disambiguate). A
plain dot never identifies a vault.

```sh
# Qualified to a single vault
ward get myapp:environments.staging.database_url
# postgres://staging.acme.internal/app

# Unqualified — resolves only if the secret-path is unique across vaults
ward get environments.staging.database_url
```

### `ward set <scope> <value>`

Set a single secret at a **scope** (`[vault:]secret-path`), passed positionally,
via `-s/--scope`, or via `--vault/--secret`.

The vault is now qualified with a `:` (`vault:file.key`) or with
`--vault/--secret` — **a plain dot no longer identifies the vault**. This is a
compat break: `ward set myapp.staging.database_url` treats
`myapp.staging.database_url` as a literal secret-path, not "vault myapp". To
write to a specific vault, qualify it as `ward set myapp:staging.database_url`
(or `ward set --vault myapp --secret staging.database_url`).

```sh
ward set myapp:staging.database_url postgres://...
ward set --vault myapp --secret staging.database_url postgres://...
```

#### Value source

| Argument | Without `--literal` | With `--literal` |
|---|---|---|
| `@<path>` | contents of the file | the string `@<path>` |
| `@@<x>` | the string `@<x>` | the string `@@<x>` |
| `-` | contents of stdin | the string `-` |
| anything else | the string as given | the string as given |

```sh
ward set app:ci.SA_JSON @sa.json
pbpaste | ward set app:ci.TOKEN -
ward set --literal app:handle @org
```

Rules for content read from a file or stdin: one trailing newline (`\n` or
`\r\n`) is removed and inner newlines are kept; an empty value, invalid UTF-8
(base64-encode binary data first) or more than 1 MiB is an error; a relative
`@<path>` resolves against the directory `ward` was run from, even with
`--dir`; `-` requires piped input (a terminal is an error). Any read error
aborts without writing, and the success line shows the origin
(`(from <path>)` / `(from stdin)`), never the value. The MCP `ward_set` tool
stores a `value` literally, or copies a secret with `from`.

#### Interactive prompt

With no value and a terminal on stdin, `ward set <scope>` (also with
`--vault/--secret`, and with `--literal`) opens a masked prompt on stderr:

```
  value for myapp:secrets.core.code.staging.RESEND_API_KEY
  > ************ (12 chars)
```

One `*` per character (at most 32, then `…`), with the exact count beside it.
Backspace removes a whole character, Ctrl+U clears the line, Enter (or the first
newline of pasted text) confirms. Ctrl+C, or Ctrl+D on an empty line, aborts with
exit 130 and writes nothing. Arrow keys, Tab and escape sequences are ignored;
what you type is always literal and is not confirmed twice. Multiline values go
through `@file`. Without a terminal the command fails with
`no value given and stdin is not a terminal — pass a value, @file or -`.

The scope is validated (vault, leaf depth, ambiguity, group) before the prompt
opens, and an existing secret is announced first:
`! <scope> already set: tok_…a9f2 (51 chars) — will be overwritten`.

#### Copy a secret with `--from`

`ward set <dst> --from <src>` copies the stored value of another secret (a leaf,
possibly in another vault with another key) without printing it:

```sh
ward set other:ci.TOKEN --from app:ci.TOKEN
```

It cannot be combined with a value or `--literal`; a subtree or missing source,
or a source equal to the destination, aborts without writing. It works in AI
mode. The MCP `ward_set` tool takes `from` instead of `value` (exactly one).

**Compat break (0.7.0):** values starting with `@` or equal to `-` are no
longer stored literally; use `--literal` or `@@`.

- Updates the value when the path already lives in exactly one file.
- Creates a new `.ward` file (named after the path) when no file defines it,
  printing a notice.
- Aborts if the path is defined in more than one file (cannot know which to set).
- Overwriting an existing secret prints `! <scope> overwritten (was: tok_…a9f2 (51 chars))`
  before the success line; the previous value is masked like in `ward get` (and
  `<sensitive>` in strict AI mode).
- If the write leaves an env var colliding with a different dot-path, it still
  succeeds and prints a non-blocking warning.

### `ward check <scope> <value|@file|->`

Check whether a value held outside ward equals the stored secret, without
printing either. The value comes from the same sources as `ward set`.

```sh
ward check app:ci.TOKEN @token.txt
pbpaste | ward check app:ci.TOKEN -
ward check app:ci.TOKEN        # masked prompt (terminal only), same keys as `ward set`
```

- Prints `match` (exit 0) or `differs` (exit 1); nothing else — no diff, length or position.
- Any error (missing key, a subtree, an unreadable file, not a ward project) exits 2 with the reason on stderr and nothing on stdout, so `differs` is never confused with a failure.
- Works in AI mode at both levels: it reveals equality only. MCP: `ward_check` (takes a `value_file`, never a literal).

### `ward unset <scope>`

Remove a single secret at a **scope** (`[vault:]secret-path`), passed
positionally, via `-s/--scope`, or via `--vault/--secret`. As with `set`, a
plain dot does not identify the vault — qualify it with `:` when needed.

```sh
ward unset myapp:staging.database_url
```

- Errors with `key not found` when the path does not exist.
- Aborts on the same multi-file ambiguity as `set`.
- Keeps the file's scaffold structure even when it removes the last secret.

### `ward config`

Open `.ward/config.yaml` in `$EDITOR`.

---

## Configuration

`.ward/config.yaml` is created by `ward init`:

```yaml
encryption:
  key_file: .ward/myapp.key  # encryption key file (gitignored); or use key_env

vaults:
  - path: ./.ward/vault      # directories to discover .ward files in
```

### encryption

| Field | Description |
|---|---|
| `key_file` | Path to the encryption key file. Gitignore this. |
| `key_env` | Name of an env var holding the encryption key. Takes precedence over `key_file`. |

### merge

Controls what happens when multiple files define the same key at the same ancestry level.

| Value | Behaviour |
|---|---|
| `merge` | Deep merge. Leaf files override ancestor values. Peer conflicts are errors. Default. |
| `override` | Last (most specific) file always wins silently. |
| `error` | Any overlapping key is an error, regardless of ancestry. |

### vaults

A list of directories to discover `.ward` files in. Each vault is walked recursively.

```yaml
vaults:
  - path: ./.ward/vault
  - path: ./infra/secrets
  - path: ../.shared/ward/vaults/shared   # outside project root is fine
```

`sources:` is accepted as a legacy alias for `vaults:`.

Vault `path` fields support shell expansion — `$VAR`, `${VAR}`, and `$(cmd)` are expanded at load time using `sh`, making configs portable across machines:

```yaml
vaults:
  - name: myapp
    path: .ward/vaults/myapp
  - name: shared
    path: $SHARED_DIR/.ward/vaults/shared
```

Each vault can use its own key by adding an `encryption` block:

```yaml
vaults:
  - name: myapp
    path: .ward/vaults/myapp
  - name: shared
    path: ../.shared/ward/vaults/shared
    encryption:
      key_file: .ward/shared.key
```

When no `encryption` block is set on a vault, ward resolves its key in order:

1. `WARD_KEY_<NAME>` env var (e.g. `WARD_KEY_SHARED`; hyphens, dots and `::` in the name become underscores, so `myfish::restricted` → `WARD_KEY_MYFISH_RESTRICTED`) — works with single or multiple vaults. The default vault `myfish` also accepts `WARD_KEY_MYFISH_DEFAULT`
2. `.ward/<name>.key` file — auto-detected when present (e.g. `.ward/myfish::restricted.key`)
3. Global `WARD_KEY` / `encryption` config

### default_dir

Where `ward new <bare-name>` places new files. Defaults to `.ward/vault`.

```yaml
default_dir: secrets
```

### WARD_KEY

`ward init` prints a `WARD_KEY=ward-<base64>` token. Set it in CI instead of mounting the key file:

```sh
export WARD_KEY=ward-AAAA...
ward exec myapp:environments.staging -- deploy
```

Use `WARD_KEY_<NAME>` for single or multiple vaults — no config needed. `<NAME>`
is the vault name upper-cased, with hyphens, dots and `::` replaced by underscores
(e.g. vault `messenger-api` → `WARD_KEY_MESSENGER_API`, sub-vault `myfish::restricted` → `WARD_KEY_MYFISH_RESTRICTED`):

```sh
# single vault
WARD_KEY_MYAPP=ward-xxx ward exec myapp:environments.staging -- deploy

# multiple vaults
WARD_KEY_MYAPP=ward-xxx WARD_KEY_SHARED=ward-yyy ward exec environments.staging -- deploy
```

---

## Env var naming

| Scenario | Env var |
|---|---|
| No scope, no `--prefixed` | Flat leaf name: `DATABASE_URL` |
| No scope, `--prefixed` | Full secret-path: `MYAPP_STAGING_DATABASE_URL` |
| Unqualified scope (`environments.staging`) | Scoped to that path, flat leaf name: `DATABASE_URL` |
| Qualified scope (`myapp:environments.staging`) | One vault, scoped to that path, flat leaf name: `DATABASE_URL` |
| Qualified scope, `--prefixed` | One vault, full secret-path: `INFRA_STAGING_DATABASE_URL` |

---

## Architecture

See [docs/architecture.md](docs/architecture.md) for a deep dive into the merge engine, ancestry detection, conflict resolution, and design decisions.

---

## License

MIT
