.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1844-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1844 demo
grafico:
	./bin/ara1844 grafico assets/grafico.svg
serve:
	./bin/ara1844 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1844 grafico /tmp/ara1844-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1844-grafico-check.svg
	./bin/ara1844 demo > /dev/null
	./bin/ara1844 plan exemplo/routes.json > /dev/null
clean:
	rm -f bin/.ara1844-bin
