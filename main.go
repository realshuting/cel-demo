package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/google/cel-go/cel"
	"github.com/kyverno/kyverno/pkg/cel/compiler"
	"github.com/kyverno/kyverno/pkg/cel/libs/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/tools/clientcmd"
)

type resourceContext struct {
	client dynamic.Interface
}

func (c *resourceContext) GetResource(apiVersion, resourceName, namespace, name string) (*unstructured.Unstructured, error) {
	gvr, err := c.ToGVR(apiVersion, resourceName)
	if err != nil {
		return nil, err
	}
	return c.client.Resource(*gvr).Namespace(namespace).Get(context.TODO(), name, metav1.GetOptions{})
}

func (c *resourceContext) ListResources(apiVersion, resourceName, namespace string, labels map[string]string) (*unstructured.UnstructuredList, error) {
	gvr, err := c.ToGVR(apiVersion, resourceName)
	if err != nil {
		return nil, err
	}
	selector := ""
	if len(labels) > 0 {
		var pairs []string
		for k, v := range labels {
			pairs = append(pairs, fmt.Sprintf("%s=%s", k, v))
		}
		selector = strings.Join(pairs, ",")
	}
	return c.client.Resource(*gvr).Namespace(namespace).List(context.TODO(), metav1.ListOptions{LabelSelector: selector})
}

func (c *resourceContext) PostResource(apiVersion, resourceName, namespace string, data map[string]any) (*unstructured.Unstructured, error) {
	return nil, fmt.Errorf("PostResource not implemented")
}

func (c *resourceContext) ToGVR(apiVersion, kind string) (*schema.GroupVersionResource, error) {
	parts := strings.Split(apiVersion, "/")
	group := ""
	version := ""
	if len(parts) == 1 {
		version = parts[0]
	} else {
		group = parts[0]
		version = parts[1]
	}
	// This is a simple mapping, in a real scenario you'd use discovery client
	return &schema.GroupVersionResource{
		Group:    group,
		Version:  version,
		Resource: kind,
	}, nil
}

func main() {
	// 1. Setup Kubernetes dynamic client
	kubeconfig := os.Getenv("KUBECONFIG")
	if kubeconfig == "" {
		kubeconfig = os.Getenv("HOME") + "/.kube/config"
	}
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		fmt.Printf("failed to build kubeconfig: %v\n", err)
		os.Exit(1)
	}
	client, err := dynamic.NewForConfig(config)
	if err != nil {
		fmt.Printf("failed to create dynamic client: %v\n", err)
		os.Exit(1)
	}

	// 2. Initialize CEL environment
	base, err := compiler.NewBaseEnv()
	if err != nil {
		fmt.Printf("failed to create base CEL environment: %v\n", err)
		os.Exit(1)
	}

	env, err := base.Extend(
		cel.Variable("resource", resource.ContextType),
		resource.Lib("", resource.Latest()),
	)
	if err != nil {
		fmt.Printf("failed to extend CEL environment: %v\n", err)
		os.Exit(1)
	}

	// 3. Compile the expression
	expression := `resource.Get("apps/v1", "deployments", "default", "nginx")`
	if len(os.Args) > 1 {
		expression = os.Args[1]
	}

	ast, issues := env.Compile(expression)
	if err := issues.Err(); err != nil {
		fmt.Printf("failed to compile CEL expression: %v\n", err)
		os.Exit(1)
	}

	prog, err := env.Program(ast)
	if err != nil {
		fmt.Printf("failed to create CEL program: %v\n", err)
		os.Exit(1)
	}

	// 4. Evaluate the expression
	resCtx := &resourceContext{client: client}
	out, _, err := prog.Eval(map[string]interface{}{
		"resource": resource.Context{ContextInterface: resCtx},
	})
	if err != nil {
		fmt.Printf("failed to evaluate CEL expression: %v\n", err)
		os.Exit(1)
	}

	// 5. Output the result
	raw := out.Value()
	content, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		fmt.Printf("Result: %v\n", raw)
	} else {
		fmt.Printf("Result:\n%s\n", string(content))
	}
}
