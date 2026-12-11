.PHONY: up down run test logs traffic reset

traffic:
	@while true; do \
		curl -s -o /dev/null http://localhost:8000/handlingar; \
		curl -s -o /dev/null http://localhost:8000/handlingar; \
		echo Sent 2 requests.;\
		sleep 1; \
	done