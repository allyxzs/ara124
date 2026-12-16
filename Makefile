.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara124-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara124 demo

grafico:
	./bin/ara124 grafico assets/grafico.svg

serve:
	./bin/ara124 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara124 grafico /tmp/ara124-grafico-check.svg
	diff assets/grafico.svg /tmp/ara124-grafico-check.svg
	./bin/ara124 demo > /dev/null
	./bin/ara124 calcular exemplo/equacao.json > /dev/null

clean:
	rm -f bin/.ara124-bin
