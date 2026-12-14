curl https://api.anthropic.com/v1/messages \
  -H "x-api-key: $ANTHROPIC_API_KEY" \
  -H "anthropic-version: 2023-06-01" \
  -H "content-type: application/json" \
  -d '{
    "model": "claude-haiku-5-5",
    "max_tokens": 300,
    "thinking": {"type": "disabled"},
    "system": "Reponn an kreyòl ayisyen.",
    "messages": [{"role": "user", "content": "Bonjou! Ki moun ki te Tousen Louvèti?"}]
  }'
