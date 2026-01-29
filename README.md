# Kyverno Resource CEL Library Demo

This project is a prototype for using the Kyverno resource CEL library in a standalone Go application. It demonstrates how to evaluate CEL expressions that interact with a Kubernetes cluster to retrieve resources.

## Installation

```bash
git clone https://github.com/realshuting/cel-demo.git
cd cel-demo
go mod tidy
go build -o cel-demo main.go
```

## Usage

### 1. Fetch a specific resource
By default, the program tries to fetch a deployment named `nginx` in the `default` namespace.

```bash
./cel-demo
```

### 2. List resources
You can pass a custom CEL expression. Note that `resource.List` returns a map, so you often need to wrap it in `dyn()` to access fields like `items` for further processing (like `.map()` or `.filter()`).

```bash
./cel-demo 'dyn(resource.List("v1", "namespaces", ""))'
```
