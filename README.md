# GCM - AI Git Commit Message Generator

🤖 Generate precise, conventional commit messages using AI via **OpenRouter**.

## Features

- ✨ **AI-Powered**: Uses OpenRouter to access Gemini, GPT, Claude, and more
- 📝 **Conventional Commits**: Follows the Conventional Commits specification
- 🎯 **Precise**: Analyzes your actual diff to generate relevant messages
- 🔄 **Interactive Mode**: Choose from multiple generated options
- ⚡ **Fast**: Optimized for quick generation

## Installation

```bash
# Clone and build
git clone https://github.com/surajsingh0/gcm.git
cd gcm
go build -o gcm ./cmd/gcm

# Or install directly
go install github.com/surajsingh0/gcm/cmd/gcm@latest
```

## Setup

Get your API key from [OpenRouter](https://openrouter.ai/keys), then:

```bash
# Save API key (recommended - persists across sessions)
gcm config set-key YOUR_OPENROUTER_API_KEY

# View current config
gcm config show
```

Or use environment variable for session-only:
```bash
# Windows
set OPENROUTER_API_KEY=your-api-key

# Linux/macOS
export OPENROUTER_API_KEY=your-api-key
```

## Commands

### Generate Commit Message

```bash
# Generate message for staged changes (default)
gcm

# Include all changes (staged + unstaged + new files)
gcm --all

# Interactive mode - choose from 3 options
gcm --interactive

# Auto-commit with the generated message
gcm --commit

# Force specific type or scope
gcm --type feat --scope auth

# Plain output (no colors)
gcm --plain

# Combine flags
gcm -i -c  # Interactive + auto-commit
```

### Configuration

```bash
# Save your API key (persists across sessions)
gcm config set-key YOUR_API_KEY

# View current configuration
gcm config show
```

### Change Model

```bash
# Use a different model (via environment variable)
set GCM_MODEL=google/gemini-3-flash-preview
gcm

# Or openai/gpt-4o, meta-llama/llama-3.1-70b-instruct, etc.
```

### Help

```bash
gcm --help           # Show all commands
gcm config --help    # Show config subcommands
gcm --version        # Show version
```

## Flags Reference

| Flag | Short | Description |
|------|-------|-------------|
| `--all` | `-a` | Include all changes (staged + unstaged + new files) |
| `--interactive` | `-i` | Show 3 options to choose from |
| `--commit` | `-c` | Auto-run `git commit -m` after generating |
| `--copy` | | Copy result to clipboard |
| `--type` | `-t` | Force a specific commit type |
| `--scope` | `-s` | Force a specific scope |
| `--plain` | | Output without colors |
| `--help` | `-h` | Show help |
| `--version` | `-v` | Show version |

## Commit Types

Following [Conventional Commits](https://www.conventionalcommits.org/):

- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Code style (formatting)
- `refactor`: Code refactoring
- `perf`: Performance improvement
- `test`: Tests
- `build`: Build system
- `ci`: CI configuration
- `chore`: Other changes

## Example Output

```
📊 5 file(s) | +48 -12 | 2 new

Modified:
  +25  -8   internal/config/config.go
  +15  -4   cmd/gcm/main.go
  +8   -0   internal/ai/client.go

New files:
  + new_feature.go
  + new_feature_test.go

🤖 Generating commit message...

📝 Generated commit message:
feat(config): add OpenRouter API support with environment variable loading
```

## Supported Models

Via OpenRouter, you can use any supported model:

| Model | ID |
|-------|---|
| **Gemini 3 Flash** | `google/gemini-3-flash-preview` |
| **Gemini 3 Pro** | `google/gemini-3-pro-preview` |
| **GPT-5** | `openai/gpt-5` |
| **GPT-5.2 Pro** | `openai/gpt-5.2-pro` |
| **Claude 4 Opus** | `anthropic/claude-opus-4` |
| **Claude 4.5 Sonnet** | `anthropic/claude-sonnet-4.5` |
| **Llama 3.3 70B** | `meta-llama/llama-3.3-70b-instruct` |
| **DeepSeek V3** | `deepseek/deepseek-chat-v3-0324` |
| **Minimax M2.1** | `minimax/minimax-m2.1` |

See full list at [openrouter.ai/models](https://openrouter.ai/models)

## License

MIT
