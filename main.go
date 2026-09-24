package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	tea "charm.land/bubbletea/v2"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// Populated at build time by goreleaser via -ldflags
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

const (
	Name              = "name"
	CpuAllocated      = "cpu-allocated"
	CpuAllocatable    = "cpu-allocatable"
	CpuPercentage     = "cpu-percentage"
	MemoryAllocated   = "memory-allocated"
	MemoryAllocatable = "memory-allocatable"
	MemoryPercentage  = "memory-percentage"
)

type Config struct {
	KubeContext  string
	NodeSelector string
}

func initializeKubeClient(flags Config) (*kubernetes.Clientset, error) {
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()

	// override with a user-provided '--context' flag
	configOverrides := &clientcmd.ConfigOverrides{
		CurrentContext: flags.KubeContext,
	}

	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, configOverrides)
	config, err := kubeConfig.ClientConfig()
	if err != nil {
		return nil, err
	}

	// Protobuf is considerably cheaper to transfer and decode than JSON.
	// Trying to optimize for faster startup
	config.AcceptContentTypes = "application/vnd.kubernetes.protobuf,application/json"
	config.ContentType = "application/vnd.kubernetes.protobuf"

	return kubernetes.NewForConfig(config)
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	kubeContext := flag.String("context", "", "The name of the kubeconfig context to use")
	nodeSelectorFlag := flag.String("node-selector", "", "Optional node label selector used to filter nodes")
	versionFlag := flag.Bool("version", false, "Print the version and exit")

	flag.Parse()

	if *versionFlag {
		fmt.Printf("daemonset-node-viewer %s (commit %s, built %s)\n", version, commit, date)
		return
	}

	// The flag values are only populated after flag.Parse(), so we dereference here
	config := Config{
		KubeContext:  *kubeContext,
		NodeSelector: *nodeSelectorFlag,
	}

	clientset, err := initializeKubeClient(config)
	if err != nil {
		slog.Error("kubernetes client initialization failed", slog.Any("error", err.Error()))
		os.Exit(1)
	}

	var nodeSelector labels.Selector
	if ns, err := labels.Parse(config.NodeSelector); err != nil {
		slog.Error("failed to parse node selector", slog.Any("error", err))
		os.Exit(1)
	} else {
		nodeSelector = ns
	}

	m := NewNodesModel()
	controller := NewController(m, clientset, nodeSelector)
	controller.Start(context.TODO())

	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		slog.Error("failed to run program", slog.Any("error", err))
		os.Exit(1)
	}
}
