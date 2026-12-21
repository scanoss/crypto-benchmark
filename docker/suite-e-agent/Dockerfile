# The container suite E agents run in (cbench agent-run --container IMAGE).
# It holds the agent and ordinary shell tools, no credential and no scanner:
#   docker build -t cbench-suite-e-agent:2.1.352 docker/suite-e-agent
FROM debian:12-slim
ARG CLAUDE_CODE_VERSION=2.1.352
RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates curl file git jq less procps python3 ripgrep \
	&& rm -rf /var/lib/apt/lists/*
RUN curl -fsSL https://claude.ai/install.sh | HOME=/opt/claude bash -s "$CLAUDE_CODE_VERSION" \
	&& ln -s "$(readlink -f /opt/claude/.local/bin/claude)" /usr/local/bin/claude \
	&& chmod -R a+rX /opt/claude \
	&& apt-get purge -y curl \
	&& mkdir -p /suite-e/project
WORKDIR /suite-e/project
