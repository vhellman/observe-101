.PHONY: up down run test logs traffic reset outage

traffic:
	@for i in $$(seq 1 10); do \
		curl -s -o /dev/null http://localhost:8000/handlingar; \
	done
	@echo "Sent 10 requests."

outage:
	@echo
	@echo "******************"
	@echo "OMG; outage broke loose!"
	@echo "******************"
	@echo
	@docker compose stop handlingar-api
	@sleep 20
	@docker compose start handlingar-api
	@echo
	@echo "******************"
	@echo "Back once again for the renegade master"
	@echo "******************"