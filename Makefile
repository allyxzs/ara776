.PHONY: build test demo analisar grafico serve assets check clean

build:
	go build -o bin/.ara776-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara776 demo

analisar:
	./bin/ara776 analisar exemplo/ambientes.json || test $$? -eq 2

grafico:
	./bin/ara776 grafico assets/grafico.svg

serve:
	./bin/ara776 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara776 grafico /tmp/ara776-grafico-check.svg
	diff assets/grafico.svg /tmp/ara776-grafico-check.svg
	./bin/ara776 demo > /dev/null
	./bin/ara776 analisar exemplo/ambientes.json || test $$? -eq 2

clean:
	rm -f bin/.ara776-bin
