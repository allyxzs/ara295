.PHONY: build test demo grafico serve assets check clean

build:
	./bin/ara295 --version

test:
	go test ./...

demo:
	./bin/ara295 demo

grafico:
	./bin/ara295 grafico > assets/grafico.svg

serve:
	./bin/ara295 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara295 grafico > /tmp/ara295-grafico-check.svg
	diff assets/grafico.svg /tmp/ara295-grafico-check.svg
	./bin/ara295 demo > /dev/null
	./bin/ara295 analisar exemplo/arquivo.json > /dev/null

clean:
	rm -f bin/.ara295-bin
