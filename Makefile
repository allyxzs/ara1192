.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1192-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1192 demo
grafico:
	./bin/ara1192 grafico assets/grafico.svg
serve:
	./bin/ara1192 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1192 grafico /tmp/ara1192-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1192-grafico-check.svg
	./bin/ara1192 demo > /dev/null
	./bin/ara1192 analyze exemplo/diario.json > /dev/null
clean:
	rm -f bin/.ara1192-bin
