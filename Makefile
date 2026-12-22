AGENTS_PATH ?= $(HOME)/.agents
CURSOR_PATH ?= $(HOME)/.cursor
CODEX_PATH ?= $(HOME)/.codex
OPENCODE_PATH ?= $(HOME)/.opencode

.PHONY: install
install:
	mkdir -p "$(AGENTS_PATH)" "$(CURSOR_PATH)" "$(CODEX_PATH)/agents" "$(OPENCODE_PATH)/agents"
	cp -R skills "$(AGENTS_PATH)/"
	cp -R .cursor/agents "$(CURSOR_PATH)/"
	cp $(filter-out agents/codex/config.toml,$(wildcard agents/codex/*.toml)) "$(CODEX_PATH)/agents/"
	cp agents/codex/config.toml "$(CODEX_PATH)/"
	cp -R agents/opencode/. "$(OPENCODE_PATH)/agents/"
