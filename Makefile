build:
	go build -o some-opensource-tool ./...

test: build
	python3 ./build_tools/auth_test_listener.py &
	AUTH_TOKEN="azr1234" ./some-opensource-tool auth --host "127.0.0.1:9999" | grep -q 'auth: success!'

.PHONY: build test
