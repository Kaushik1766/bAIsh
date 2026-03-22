# bAIsh

Linux AI CLI assistant in Go using local `tinyllama` via Ollama.

## Features (MVP)
- AI command generation from natural language (`generate`)
- AI command correction (`correct`)
- AI command completion/correction for Bash Tab integration (`complete`)
- Safety policy for blocking known dangerous commands
- Interactive confirm-to-run for generated commands

## Requirements
- Linux
- Go 1.23+
- Ollama installed and running
- TinyLlama model pulled

```bash
ollama pull tinyllama
ollama serve
```

## Build

```bash
go build -o baish ./cmd/baish
```

## Quick start

```bash
./baish doctor
./baish generate "find largest files in current directory"
./baish correct --line "git sttus"
./baish complete --line "docker ps -"
```

## Bash integration (Tab replacement)

Add to `~/.bashrc`:

```bash
eval "$(baish init bash)"
```

Behavior:
- Press Tab once
- bAIsh sends current command line to TinyLlama
- If suggestion exists, current command line is replaced with suggestion

## Zsh integration (Tab replacement)

Add to `~/.zshrc`:

```zsh
eval "$(baish init zsh)"
```

Place this line near the end of `~/.zshrc`, after Oh My Zsh, `compinit`, and plugin setup.

Behavior:
- Press Tab once
- bAIsh sends current command line to TinyLlama
- If suggestion exists, current command line is replaced with suggestion
- If no suggestion is returned, zsh falls back to whatever widget Tab was already using (Oh My Zsh completion/menu)

## Safety model
- Blocks dangerous patterns such as `rm -rf`, `dd if=`, `curl|sh`, `mkfs`
- Marks risky commands (e.g., `sudo`) as high risk
- Generated commands require confirmation before execution

## Environment variables
- `BAISH_MODEL` (default `tinyllama`)
- `BAISH_OLLAMA_HOST` (default `http://127.0.0.1:11434`)
- `BAISH_TIMEOUT_MS` (default `2500`)
- `BAISH_SAFETY_MODE` (`strict` or `permissive`, default `strict`)
- `BAISH_AUDIT_LOG` (default `~/.baish/audit.log`)

## Notes
- This tool does not auto-run completion/correction suggestions.
- Keep Ollama local for privacy and lower risk.
- TinyLlama quality varies; always verify commands before execution.

## WSL troubleshooting
- If `baish doctor` fails in WSL, first run `baish doctor` from Windows to verify Ollama itself is healthy.
- In WSL, bAIsh now auto-falls back to `ollama.exe` when HTTP detection is unreliable.
- If needed, set host explicitly in WSL:

```bash
export BAISH_OLLAMA_HOST="http://$(ip route | awk '/default/ {print $3}'):11434"
```

- If Windows Ollama is bound only to `127.0.0.1`, restart it with:

```powershell
$env:OLLAMA_HOST='0.0.0.0:11434'
ollama serve
```
