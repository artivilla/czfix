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

Or use an OpenAI API key:
```bash
unset GROQ_API_KEY # Groq takes precedence when both keys are set.
export OPENAI_API_KEY="your-openai-api-key-here"
```

| Environment variable | API endpoint | Model |
| --- | --- | --- |
| `GROQ_API_KEY` | `https://api.groq.com/openai/v1/chat/completions` | `openai/gpt-oss-120b` |
| `OPENAI_API_KEY` | `https://api.openai.com/v1/chat/completions` | `gpt-4.1-mini` |

Keys are passed unchanged as Bearer credentials, with no prefix or length
validation. This accommodates OpenAI key formats such as `sk-...`,
`sk-proj-...`, and `sk-svcacct-...`; the key must be valid and authorised to
call the selected model. OpenAI Admin keys are for administration, not model
requests. See the [OpenAI authentication documentation](https://developers.openai.com/api/reference/overview).

[Groq's OpenAI compatibility](https://console.groq.com/docs/openai) refers to
the API request format. Groq-issued keys and OpenAI-issued keys are not
interchangeable; put each key in its matching environment variable.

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
2. czfix sends your message to the selected provider and model above with specific instructions
3. The AI converts it to proper Conventional Commits format using standard types:
   - `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`

## Requirements

- Go 1.24.5 or later
- A Groq API key in `GROQ_API_KEY` or an OpenAI API key in `OPENAI_API_KEY`

## License

Licensed under the terms specified in the LICENSE file.
