.PHONY: help build run test demo verify clean
help:
	@echo 'build / 编译    run / 运行    demo / 演示    test / 测试    verify / 验收    clean / 清理构建产物'
	@echo 'make run ARGS="agent"    make demo    make verify'
	@echo "Linux lab / 实验机: LAB_HOST=user@host make lab-setup; make test-e2e; make lab-up; make lab-status; make lab-down"
build: bin/flanneld bin/kube-apiserver bin/kubectl bin/kube-controller-manager bin/kube-scheduler bin/kubelet bin/kube-proxy
	go build -o bin/k3s .
ARGS ?= server
run: build
	./bin/k3s $(ARGS)
test:
	go test ./...
demo: build
	sh scripts/demo.sh
verify: test
	go vet ./...
	go test -race ./...
ifeq ($(shell uname -s),Linux)
	$(MAKE) build
	sh tests/verify.sh
else
	$(MAKE) test-e2e
endif
clean:
	rm -f bin/flanneld bin/k3s bin/kube-apiserver bin/kubectl bin/kube-controller-manager bin/kube-scheduler bin/kubelet bin/kube-proxy

bin/kube-apiserver: tools/apiserver/main.go tools/go.mod tools/go.sum
	cd tools && CGO_ENABLED=0 go build -mod=readonly -ldflags='-s -w' -o ../$@ ./apiserver

bin/kubectl bin/kube-controller-manager bin/kube-scheduler bin/kubelet bin/kube-proxy: tools/go.mod tools/go.sum
	cd tools && CGO_ENABLED=0 go build -mod=readonly -ldflags='-s -w' -o ../$@ k8s.io/kubernetes/cmd/$(@F)

LAB_ARCH ?= amd64
export LAB_HOST LAB_ARCH LAB_ROOT SERVERS AGENTS
.PHONY: linux lab-setup lab-up lab-down lab-status test-integration test-e2e
linux:
	mkdir -p bin/linux
	cd tools && GOOS=linux GOARCH=$(LAB_ARCH) CGO_ENABLED=0 go build -mod=readonly -ldflags='-s -w' -o ../bin/linux/flanneld ./flanneld
	GOOS=linux GOARCH=$(LAB_ARCH) CGO_ENABLED=0 go build -ldflags='-s -w' -o bin/linux/k3s .
	cd tools && GOOS=linux GOARCH=$(LAB_ARCH) CGO_ENABLED=0 go build -mod=readonly -ldflags='-s -w' -o ../bin/linux/kube-apiserver ./apiserver
	cd tools && GOOS=linux GOARCH=$(LAB_ARCH) CGO_ENABLED=0 go build -mod=readonly -ldflags='-s -w' -o ../bin/linux/ k8s.io/kubernetes/cmd/kubectl k8s.io/kubernetes/cmd/kube-controller-manager k8s.io/kubernetes/cmd/kube-scheduler k8s.io/kubernetes/cmd/kubelet k8s.io/kubernetes/cmd/kube-proxy
lab-setup: linux
	sh scripts/lab.sh setup
lab-up:
	sh scripts/lab.sh up
lab-down:
	sh scripts/lab.sh down
lab-status:
	sh scripts/lab.sh status
test-integration:
	go test -count=1 ./pkg/cluster ./pkg/server
test-e2e:
	sh scripts/lab.sh verify

bin/flanneld: tools/go.mod tools/go.sum tools/flanneld/main.go
	cd tools && CGO_ENABLED=0 go build -mod=readonly -ldflags='-s -w' -o ../$@ ./flanneld
