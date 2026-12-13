#  for making life easier :)


build-dev:
	docker build -t gupshup -f containers/images/Dockerfile . && docker build -t gupshup-turn -f containers/images/Dockerfile.turn .

clean-dev:
	docker-compose -f containers/composes/dc.dev.yml down

run-dev:
	docker-compose -f containers/composes/dc.dev.yml up

logs-dev:
	docker-compose -f containers/composes/dc.dev.yml logs -f --tail 100
