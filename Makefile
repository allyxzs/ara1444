.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1444-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1444 demo
grafico:
	./bin/ara1444 grafico assets/grafico.svg
serve:
	./bin/ara1444 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1444 grafico /tmp/ara1444-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1444-grafico-check.svg
	./bin/ara1444 demo > /dev/null
	./bin/ara1444 hunt exemplo/transitos.json > /dev/null
clean:
	rm -f bin/.ara1444-bin
