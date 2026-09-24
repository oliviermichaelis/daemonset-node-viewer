package main

import (
	"cmp"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

type Node struct {
	mu   sync.RWMutex
	node corev1.Node
	pods map[objectKey]*Pod
}

func (n *Node) Update(node *corev1.Node) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.node = *node
}

func (n *Node) Name() string {
	n.mu.RLock()
	defer n.mu.RUnlock()

	return n.node.Name
}

func (n *Node) AllocatableCpu() float64 {
	n.mu.RLock()
	defer n.mu.RUnlock()

	return n.node.Status.Allocatable.Cpu().AsApproximateFloat64()
}

func (n *Node) AllocatedCpu() float64 {
	n.mu.RLock()
	defer n.mu.RUnlock()

	var total resource.Quantity
	for _, p := range n.pods {
		total.Add(p.requested()[corev1.ResourceCPU])
	}

	return total.AsApproximateFloat64()
}

func (n *Node) CpuRatio() float64 {
	allocatable := n.AllocatableCpu()
	allocated := n.AllocatedCpu()

	// A node whose status hasn't been reported yet has no allocatable CPU, which would otherwise make this NaN
	if allocatable == 0 {
		return 0
	}

	return allocated / allocatable
}

func (n *Node) MemoryAllocated() float64 {
	n.mu.RLock()
	defer n.mu.RUnlock()

	var total resource.Quantity
	for _, p := range n.pods {
		total.Add(p.requested()[corev1.ResourceMemory])
	}

	return total.AsApproximateFloat64()
}

func (n *Node) MemoryAllocatedMi() int {
	return int(math.Round(n.MemoryAllocated() / (1024 * 1024)))
}

func (n *Node) AllocatableMemory() float64 {
	n.mu.RLock()
	defer n.mu.RUnlock()

	return n.node.Status.Allocatable.Memory().AsApproximateFloat64()
}

func (n *Node) AllocatableMemoryMi() int {
	return int(math.Round(n.AllocatableMemory() / (1024 * 1024)))
}

func (n *Node) MemoryRatio() float64 {
	allocatable := n.AllocatableMemoryMi()
	allocated := n.MemoryAllocatedMi()

	if allocatable == 0 {
		return 0
	}

	return float64(allocated) / float64(allocatable)
}

func (n *Node) ProviderID() string {
	n.mu.RLock()
	defer n.mu.RUnlock()

	return n.node.Spec.ProviderID
}

// Pods returns the pods scheduled onto the node, sorted by namespace and name
func (n *Node) Pods() []*Pod {
	n.mu.RLock()
	pods := slices.Collect(maps.Values(n.pods))
	n.mu.RUnlock()

	slices.SortFunc(pods, func(a, b *Pod) int {
		return cmp.Or(
			strings.Compare(a.Namespace(), b.Namespace()),
			strings.Compare(a.Name(), b.Name()),
		)
	})
	return pods
}

func (n *Node) AddPod(pod *Pod) {
	n.mu.Lock()
	defer n.mu.Unlock()
	key := objectKey{
		namespace: pod.Namespace(),
		name:      pod.Name(),
	}

	n.pods[key] = pod
}

func (n *Node) DeletePod(namespace, name string) {
	n.mu.Lock()
	defer n.mu.Unlock()

	key := objectKey{
		namespace: namespace,
		name:      name,
	}

	delete(n.pods, key)
}

func NewNode(node *corev1.Node) *Node {
	return &Node{
		node: *node,
		pods: make(map[objectKey]*Pod),
	}
}
