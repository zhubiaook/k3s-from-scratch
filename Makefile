.PHONY: help build run test demo verify clean
help:
	@echo 'build / 编译    run / 运行    demo / 演示    test / 测试    verify / 验收    clean / 清理构建产物'
	@echo 'make run ARGS="agent"    make demo    make verify'
build: bin/kube-apiserver bin/kubectl bin/kube-controller-manager bin/kube-scheduler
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
	rm -f bin/k3s bin/kube-apiserver bin/kubectl bin/kube-controller-manager bin/kube-scheduler

bin/kube-apiserver: tools/apiserver/main.go tools/go.mod tools/go.sum
	cd tools && CGO_ENABLED=0 go build -mod=readonly -ldflags='-s -w' -o ../$@ ./apiserver

bin/kubectl bin/kube-controller-manager bin/kube-scheduler: tools/go.mod tools/go.sum
	cd tools && CGO_ENABLED=0 go build -mod=readonly -ldflags='-s -w' -o ../$@ k8s.io/kubernetes/cmd/$(@F)
