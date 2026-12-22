AGENTS_PATH ?= $(HOME)/.agents
CURSOR_PATH ?= $(HOME)/.cursor
CODEX_PATH ?= $(HOME)/.codex
OPENCODE_PATH ?= $(HOME)/.opencode

.PHONY: install
install:
	@test -d skills || { echo "install: missing required source skills/" >&2; exit 1; }
	@test -d .cursor/agents || { echo "install: missing required source .cursor/agents/" >&2; exit 1; }
	@test -d agents/codex || { echo "install: missing required source agents/codex/" >&2; exit 1; }
	@test -f agents/codex/config.toml || { echo "install: missing required source agents/codex/config.toml" >&2; exit 1; }
	@test -d agents/opencode || { echo "install: missing required source agents/opencode/" >&2; exit 1; }
	mkdir -p "$(AGENTS_PATH)/skills" "$(CURSOR_PATH)/agents" "$(CODEX_PATH)" "$(CODEX_PATH)/agents" "$(OPENCODE_PATH)/agents"
	@copied=0; \
	for dir in skills/*/; do \
		[ -f "$${dir}SKILL.md" ] || continue; \
		name=`basename "$$dir"`; \
		mkdir -p "$(AGENTS_PATH)/skills/$$name"; \
		cp -R "$${dir}." "$(AGENTS_PATH)/skills/$$name/"; \
		find "$(AGENTS_PATH)/skills/$$name" -name '.DS_Store' -delete; \
		copied=1; \
	done; \
	if [ "$$copied" -eq 0 ]; then echo "install: no skill directories with SKILL.md" >&2; exit 1; fi
	@copied=0; \
	for f in .cursor/agents/*.md; do \
		[ -f "$$f" ] || continue; \
		cp "$$f" "$(CURSOR_PATH)/agents/"; \
		copied=1; \
	done; \
	if [ "$$copied" -eq 0 ]; then echo "install: missing Cursor Markdown agents in .cursor/agents/" >&2; exit 1; fi
	@copied=0; \
	for f in agents/codex/*.toml; do \
		[ -f "$$f" ] || continue; \
		[ "`basename "$$f"`" = "config.toml" ] && continue; \
		cp "$$f" "$(CODEX_PATH)/agents/"; \
		copied=1; \
	done; \
	if [ "$$copied" -eq 0 ]; then echo "install: missing Codex role files in agents/codex/" >&2; exit 1; fi
	cp "agents/codex/config.toml" "$(CODEX_PATH)/config.toml"
	@copied=0; \
	for f in agents/opencode/*.md; do \
		[ -f "$$f" ] || continue; \
		cp "$$f" "$(OPENCODE_PATH)/agents/"; \
		copied=1; \
	done; \
	if [ "$$copied" -eq 0 ]; then echo "install: missing OpenCode Markdown agents in agents/opencode/" >&2; exit 1; fi
