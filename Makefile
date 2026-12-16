.PHONY: help build run test demo verify clean
help:
	@echo 'build / 编译    run / 运行    demo / 演示    test / 测试    verify / 验收    clean / 清理构建产物'
	@echo 'make run ARGS="agent"    make demo    make verify'
	@echo "Linux lab / 实验机: LAB_HOST=user@host make lab-setup; make test-e2e; make lab-up; make lab-status; make lab-down"
	@echo 'Linux verification / Linux 验证: make test-ha; make test-topology; make test-operations; make package; make test-distribution'
	@echo 'Topology / 拓扑: make lab-up SERVERS=3 AGENTS=2'
	@echo "Branch and Docker tests / 分支与容器测试: make check-stages; make test-docker"
ifeq ($(shell uname -s),Linux)
build: bin/flanneld bin/kubectl bin/kube-proxy
else
build:
endif
	go build -o bin/k3s .
ARGS ?= server
run: build
	./bin/k3s $(ARGS)
test:
	go test ./...
ifeq ($(shell uname -s),Linux)
demo: build
	sh scripts/demo.sh
else
demo: test-e2e
endif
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


bin/kubectl bin/kube-proxy: tools/go.mod tools/go.sum
	cd tools && CGO_ENABLED=0 go build -mod=readonly -ldflags='-s -w' -o ../$@ k8s.io/kubernetes/cmd/$(@F)

LAB_ARCH ?= amd64
export LAB_HOST LAB_ARCH LAB_ROOT SERVERS AGENTS
.PHONY: linux lab-setup lab-up lab-down lab-status test-integration test-e2e
linux:
	mkdir -p bin/linux
	GOOS=linux GOARCH=$(LAB_ARCH) CGO_ENABLED=0 go build -mod=readonly -ldflags='-s -w' -o bin/linux/etcd go.etcd.io/etcd/server/v3
	cd tools && GOOS=linux GOARCH=$(LAB_ARCH) CGO_ENABLED=0 go build -mod=readonly -ldflags='-s -w' -o ../bin/linux/flanneld ./flanneld
	GOOS=linux GOARCH=$(LAB_ARCH) CGO_ENABLED=0 go build -ldflags='-s -w' -o bin/linux/k3s .
	cd tools && GOOS=linux GOARCH=$(LAB_ARCH) CGO_ENABLED=0 go build -mod=readonly -ldflags='-s -w' -o ../bin/linux/ k8s.io/kubernetes/cmd/kubectl k8s.io/kubernetes/cmd/kube-proxy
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

.PHONY: test-ha
test-ha:
	sh scripts/lab.sh ha

.PHONY: test-operations
test-operations:
	sh scripts/lab.sh operations


.PHONY: package test-distribution
package:
	sh scripts/lab.sh package
test-distribution:
	sh scripts/lab.sh distribution

.PHONY: test-docker check-stages
test-docker:
	sh tests/docker.sh
check-stages:
	sh scripts/check-stages.sh

.PHONY: test-topology
test-topology:
	sh scripts/lab.sh topology
