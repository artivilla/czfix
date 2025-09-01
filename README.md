# czfix

A simple CLI tool that converts free-form commit messages into [Conventional Commits](https://www.conventionalcommits.org/) format using AI assistance.

## What makes czfix different

Unlike other commit message tools, **czfix doesn't generate commit messages from scratch**. Instead, it takes your existing commit message and reformats it into proper Conventional Commits format. This approach gives you full control over the content while ensuring consistent formatting.

czfix is focused and lightweight - it doesn't handle changelog generation, version bumping, or other git workflow automation. It simply helps you manually write commits with AI-assisted formatting.

## Installation

Build from source:
```bash
go build -ldflags "-s -w" -o czfix
```

## Usage

Set your OpenAI API key:
```bash
export OPENAI_API_KEY="your-api-key-here"
```

Convert a free-form commit message:
```bash
czfix "fixed bright blue cars"
# Output: fix: bright blue cars

czfix "added user authentication system"
# Output: feat: add user authentication system

czfix "updated documentation for API endpoints"
# Output: docs: update API endpoints documentation
```

## How it works

1. You provide a natural language description of your changes
2. czfix sends your message to GPT-4o-mini with specific instructions
3. The AI converts it to proper Conventional Commits format using standard types:
   - `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`

## Requirements

- Go 1.24.5 or later
- OpenAI API key set as `OPENAI_API_KEY` environment variable

## License

Licensed under the terms specified in the LICENSE file.