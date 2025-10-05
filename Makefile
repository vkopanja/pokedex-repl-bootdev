.PHONY: build clean

build:
	go build -o bin/pokedex .

clean:
	rm -rf bin/
