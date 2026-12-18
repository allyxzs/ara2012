.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2012-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2012 demo
grafico:
	./bin/ara2012 grafico assets/grafico.svg
serve:
	./bin/ara2012 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2012 grafico /tmp/ara2012-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2012-grafico-check.svg
	./bin/ara2012 demo > /dev/null
	./bin/ara2012 mission exemplo/cenario.json > /dev/null
clean:
	rm -rf target __pycache__ tools/__pycache__ bin/.ara2012-bin
