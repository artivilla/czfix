# czfix

A simple CLI tool that converts free-form commit messages into [Conventional Commits](https://www.conventionalcommits.org/) format and commits staged changes using Git.

## What makes czfix different

czfix takes your description, formats it as a Conventional Commit subject, then runs `git commit -m` with that subject. Stage the changes you want committed before running it.

czfix commits only what Git has staged; it does not stage files for you.

## Installation

Build from source:
```bash
go build -ldflags "-s -w" -o czfix
```

To replace the executable on your PATH:
```bash
go build -ldflags "-s -w" -o "$HOME/.local/bin/czfix"
```

Check which executable your shell uses with `command -v czfix`. To run the
local build directly, use `./czfix`.

## Usage

Set your Groq API key:
```bash
export GROQ_API_KEY="your-api-key-here"
```

Commit staged changes with a generated message:
```bash
czfix "fixed bright blue cars"
# Runs: git commit -m "fix: bright blue cars"

czfix "added user authentication system"
# Runs: git commit -m "feat: add user authentication system"

czfix "updated documentation for API endpoints"
# Runs: git commit -m "docs: update API endpoints documentation"
```

## How it works

1. You provide a natural language description of your changes
2. czfix sends your message to Groq's `openai/gpt-oss-120b` model with specific instructions
3. The AI converts it to proper Conventional Commits format using standard types:
   - `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`

## Requirements

- Go 1.24.5 or later
- Groq API key set as `GROQ_API_KEY` environment variable

## License

Licensed under the terms specified in the LICENSE file.
