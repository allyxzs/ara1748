.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1748-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1748 demo
grafico:
	./bin/ara1748 grafico assets/grafico.svg
serve:
	./bin/ara1748 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1748 grafico /tmp/ara1748-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1748-grafico-check.svg
	./bin/ara1748 demo > /dev/null
	./bin/ara1748 plan exemplo/rio.json > /dev/null
clean:
	rm -f bin/.ara1748-bin
