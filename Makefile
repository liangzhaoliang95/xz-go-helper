RELEASE_REMOTE ?= origin
export RELEASE_REMOTE

.PHONY: tag
tag:
	@python3 scripts/tag.py
