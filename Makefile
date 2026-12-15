.PHONY: build package test preview clean

build:
	./scripts/build.sh

package:
	./scripts/package.sh

test:
	go vet ./...
	go test ./...
	python3 -m py_compile client/kindle_face.py integrations/claude-code/hook.py relay/relay.py
	sh -n kindle/extensions/agentface/bin/start.sh
	sh -n kindle/extensions/agentface/bin/stop.sh
	sh -n kindle/extensions/agentface/bin/status.sh

# Render every face to dist/previews/*.png at Paperwhite 2 size.
preview: build
	mkdir -p dist/previews
	@for agent in muse claude-code; do \
	  for state in idle thinking working waiting done error sleep; do \
	    ./dist/agentface-host render $$agent $$state "preview" \
	      dist/previews/$$agent-$$state.png 758 1024; \
	  done; \
	done
	ls dist/previews

clean:
	rm -rf dist kindle/extensions/agentface/bin/agentface-armv7 \
		kindle/extensions/agentface/bin/agentface-arm64
