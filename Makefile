build-cluster:
	task -d ./simple-k8s-labs/ build

remove-cluster:
	task -d ./simple-k8s-labs/ destroy

run-with-informer:
	go run ./cmd/informer/main.go

run-with-noinformer:
	go run ./cmd/noinformer/main.go
