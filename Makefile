.PHONY: help build run test demo verify clean
help:
	@echo 'build / 编译    run / 运行    demo / 演示    test / 测试    verify / 验收    clean / 清理构建产物'
	@echo 'make run ARGS="agent"    make demo    make verify'
build:
	go build -o bin/k3s .
ARGS ?= server
run: build
	./bin/k3s $(ARGS)
test:
	go test ./...
demo: build
	sh scripts/demo.sh
verify: build test
	go vet ./...
	go test -race ./...
	sh tests/verify.sh
clean:
	rm -f bin/k3s
