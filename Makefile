.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1352-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1352 demo
grafico:
	./bin/ara1352 grafico assets/grafico.svg
serve:
	./bin/ara1352 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1352 grafico /tmp/ara1352-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1352-grafico-check.svg
	./bin/ara1352 demo > /dev/null
	./bin/ara1352 audit exemplo/registros.json > /dev/null
clean:
	rm -f bin/.ara1352-bin
