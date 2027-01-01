# GitPuller

A Go command-line program that lists the repositories of a GitHub user or
organisation through the GitHub REST API, clones them with `git`, packs them into
a ZIP file and serves that file over HTTP.

## Which repositories are processed

| Mode | Token | Repositories |
|---|---|---|
| `users` | none | Public repositories owned by the user |
| `users` | your own account | Public and private repositories you own |
| `users` | another account | Public repositories owned by that user |
| `orgs` | none | Public repositories of the organisation |
| `orgs` | set | Every repository of the organisation that the token can read |

All result pages are read, and at most four repositories are cloned at a time.

## Requirements

- Go 1.25 or later
- Git 2.31 or later on the `PATH`
- For private repositories, a GitHub
  [personal access token](https://github.com/settings/tokens) with read access to
  them

## Usage

```bash
git clone https://github.com/charafzellou/GitPuller
cd GitPuller
make init
```

`make init` creates `.env` from `.env.dist` if there is none, and runs
`go mod tidy`. Edit `.env`:

```bash
MODE=users
PSEUDONAME=octocat
PERSONAL_ACCESS_TOKEN=your_token
```

Then run:

```bash
make run     # or: make build, which writes bin/gitpuller
```

The Makefile loads `.env`; the program itself only reads environment variables.
Output paths are relative to `src/`, so if you run the built binary, start it from
that directory.

| Variable | Required | Meaning |
|---|---|---|
| `MODE` | yes | `users` or `orgs` |
| `PSEUDONAME` | yes | User or organisation name |
| `PERSONAL_ACCESS_TOKEN` | no | GitHub token. Leave it empty or remove the line to work without one |
| `LISTEN_ADDR` | no | Address of the download server, default `127.0.0.1:3000` |

## What a run produces

| Path | Contents |
|---|---|
| `assets/<name>/<repo>/` | Clone, checked out (detached HEAD) at the newest commit across its branches |
| `assets/<name>/<timestamp>.csv` | Name, clone URL and private flag of each repository |
| `assets/<name>.zip` | ZIP of `assets/<name>/`, including the `.git` folders |

The program then keeps running and serves the ZIP at
`http://localhost:3000/download` until you stop it.

Running it again fetches into the existing clones. Local branches are not moved;
new commits are in the `origin/*` branches and the checked out commit.

## Limits

- An error on any repository stops the whole run.
- Without a token GitHub allows 60 API requests per hour. The program uses one
  request per repository plus one per branch, so larger accounts need a token.

## Security

- The token is not printed. It is sent to `git` as an HTTP header through the
  environment, so it is not written into the clones.
- The download server has no authentication. It listens on `127.0.0.1` only.
  If you change `LISTEN_ADDR`, anyone who can reach the port can download the ZIP,
  including any private code in it.

## Docker

```bash
make docker-build
make docker-run
```

`docker-run` passes `MODE`, `PSEUDONAME` and `PERSONAL_ACCESS_TOKEN` from `.env`,
writes to `assets/` in the repository and publishes the server on
`127.0.0.1:3000`. Inside the container the server listens on all interfaces. On
Linux the files in `assets/` belong to root.

## Author

[Charaf Zellou](https://github.com/charafzellou)

## Licence

GNU AGPL v3.0. See [`LICENSE.md`](LICENSE.md).
