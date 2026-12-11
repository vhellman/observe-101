.PHONY: up down run test logs traffic reset

traffic:
	@for i in $$(seq 1 10); do \
		curl -s -o /dev/null http://localhost:8000/handlingar; \
	done
	@echo "Sent 10 requests."