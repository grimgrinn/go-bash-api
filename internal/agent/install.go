package agent

func GetAgentScript(callbackURL, scriptPath string) string {
	return `#!/bin/bash
	
	# Агент
	SCRIPT_PATH="` + scriptPath + `"
	CALLBACK_URL="` + callbackURL + `" 
	USER=$(whoami)

	# Отправка
	send_event() {
		local action=$1
		local time=$(date -Iseconds)
		curl -X POST $CALLBACK_URL \
		-H "Content-Type: application/json" \
		-d "{\"user\":\"$USER\",\"script\":\"$SCRIPT_PATH\",\"action\":\"$action\",\"time\":\"$time\"}" \
		-s -o /dev/null
	}

	send_event "open"

	# Монитор
	LAST_MOD=0
	while true; do
		if [ -f "$SCRIPT_PATH" ]; then
			CURRENT=$(stat -c %Y "$SCRIPT_PATH" 2>/dev/null)
			if [ "$CURRENT" != "$LAST_MOD" ]; then
				LAST_MOD=$CURRENT
				send_event "execute"
			fi
		fi
		sleep 0.5
	done
`
}

func InstallCommand(agentScript string) string {
	return `cat > /tmp/agent.sh << 'EOF'` + agentScript + `
	EOF
	chmod +x /tmp/agent.sh
	nohup /tmp/agent.sh > /tmp/agent.log 2>&1 &
	echo "Agent installed and started"
	`
}
