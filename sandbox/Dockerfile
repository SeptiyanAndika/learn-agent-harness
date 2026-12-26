FROM python:3.13-slim
# Install only what the agent needs for its job: a few tools and the
# libraries it validates numbers with. There is no network inside the
# container, so everything the agent may use is installed here, now.
RUN pip install --no-cache-dir numpy pandas \
 && apt-get update \
 && apt-get install -y --no-install-recommends jq sqlite3 \
 && rm -rf /var/lib/apt/lists/*
