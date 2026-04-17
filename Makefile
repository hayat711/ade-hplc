.PHONY: all build build-windows build-linux build-mac clean test install run help generate-testdata test-with-data

# Binary names
BINARY_NAME=ade
TESTDATA_GENERATOR=generate-testdata
VERSION=2.0.0

# Build flags
LDFLAGS=-ldflags "-s -w -X github.com/hayat711/ade/internal/version.Version=$(VERSION)"
BUILD_FLAGS=-trimpath

all: build

help:
	@echo "ADE (Agilent Data Extractor) - Build System"
	@echo ""
	@echo "Available targets:"
	@echo "  build               - Build ADE for current platform"
	@echo "  build-testgen       - Build test data generator"
	@echo "  build-all           - Build ADE and test generator"
	@echo "  generate-testdata   - Generate synthetic test data"
	@echo "  test                - Run tests"
	@echo "  test-with-data      - Generate test data and run full test suite"
	@echo "  run                 - Build and run ADE"
	@echo "  run-test            - Run ADE with test data"
	@echo "  clean               - Remove build artifacts"
	@echo "  install             - Install to GOPATH/bin"
	@echo ""

deps:
	@echo "📦 Downloading dependencies..."
	go mod download
	go mod verify

build: deps
	@echo "🔨 Building ADE..."
	go build $(BUILD_FLAGS) $(LDFLAGS) -o $(BINARY_NAME) ./cmd/ade
	@echo "✅ Build complete: $(BINARY_NAME)"

build-testgen: deps
	@echo "🔨 Building test data generator..."
	go build $(BUILD_FLAGS) -o $(TESTDATA_GENERATOR) ./cmd/generate-testdata
	@echo "✅ Build complete: $(TESTDATA_GENERATOR)"

build-both: build build-testgen
	@echo "✅ Both binaries built successfully!"

generate-testdata: build-testgen
	@echo "🔬 Generating synthetic test data..."
	./$(TESTDATA_GENERATOR)
	@echo "✅ Test data generated in: ./test/fixtures"

generate-complex: build-testgen
	@echo "🔬 Generating complex test data..."
	./$(TESTDATA_GENERATOR) -complex
	@echo "✅ Complex test data generated in: ./test/fixtures"

test:
	@echo "🧪 Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	@echo "✅ Tests complete"

test-with-data: generate-testdata test
	@echo "✅ Full test suite with generated data complete!"

test-coverage: test
	@echo "📊 Generating coverage report..."
	go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report: coverage.html"

run: build
	@echo "🚀 Running ADE..."
	./$(BINARY_NAME)

run-test: build generate-testdata
	@echo "🚀 Running ADE with test data..."
	./$(BINARY_NAME) -datadir ./test/fixtures -output ./test_output -verbose

run-verbose: build
	@echo "🚀 Running ADE (verbose mode)..."
	./$(BINARY_NAME) -verbose

demo: build-both generate-testdata
	@echo "🎬 Running full demo..."
	@echo ""
	@echo "1️⃣ Generated test data in: ./test/fixtures"
	@ls -lh ./test/fixtures/ | head -10
	@echo ""
	@echo "2️⃣ Running extraction..."
	@./$(BINARY_NAME) -datadir ./test/fixtures -output ./demo_output -verbose
	@echo ""
	@echo "3️⃣ Results:"
	@ls -lh ./demo_output/
	@echo ""
	@echo "✅ Demo complete! Check ./demo_output/ for results"

clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -f $(BINARY_NAME) $(TESTDATA_GENERATOR)
	rm -rf build/
	rm -rf output/
	rm -rf test_output/
	rm -rf demo_output/
	rm -rf test/fixtures/*.dx
	rm -rf test/fixtures/*.rx
	rm -rf test/fixtures/manifest.xml
	rm -f coverage.out coverage.html
	go clean
	@echo "✅ Clean complete"

install: deps
	@echo "📦 Installing ADE..."
	go install $(LDFLAGS) ./cmd/ade
	go install ./cmd/generate-testdata
	@echo "✅ Installed to $(GOPATH)/bin/"

validate: build generate-testdata
	@echo "🔍 Validating test extraction..."
	@./$(BINARY_NAME) -datadir ./test/fixtures -output ./validation -formats json
	@echo ""
	@echo "Checking sample1.json structure..."
	@cat ./validation/sample1.json | head -20
	@echo ""
	@echo "✅ Validation complete"

benchmark:
	@echo "⚡ Running benchmarks..."
	go test -bench=. -benchmem ./...

lint:
	@echo "🔍 Running linters..."
	golangci-lint run
	@echo "✅ Lint complete"

fmt:
	@echo "💅 Formatting code..."
	go fmt ./...
	@echo "✅ Format complete"

vet:
	@echo "🔍 Running go vet..."
	go vet ./...
	@echo "✅ Vet complete"

mod-tidy:
	@echo "🧹 Tidying go.mod..."
	go mod tidy
	@echo "✅ Mod tidy complete"

check: fmt vet lint test
	@echo "✅ All checks passed!"

version:
	@echo "ADE version $(VERSION)"
	@go version

doctor:
	@echo "🏥 Running system check..."
	@go version
	@echo ""
	@echo "Go environment:"
	@go env GOPATH
	@go env GOROOT
	@echo ""
	@echo "Checking dependencies..."
	@go mod verify
	@echo ""
	@echo "✅ System check complete"

.PHONY: quick-test
quick-test: build-both
	@echo "⚡ Quick test..."
	@./$(TESTDATA_GENERATOR) -output ./quick-test-data
	@./$(BINARY_NAME) -datadir ./quick-test-data -output ./quick-test-output
	@echo "Files extracted:"
	@ls ./quick-test-output/
	@rm -rf ./quick-test-data ./quick-test-output
	@echo "✅ Quick test passed!"