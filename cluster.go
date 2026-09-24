package main

import (
	"maps"
	"slices"
	"strings"
	"sync"
)

type objectKey struct {
	namespace string
	name      string
}

type cluster struct {
	mu sync.RWMutex

	nodes map[string]*Node
	pods  map[objectKey]*Pod

	changed chan struct{} // used to signal to the UI to re-render
}

func (c *cluster) Changed() <-chan struct{} {
	return c.changed
}

func (c *cluster) Notify() {
	select {
	case c.changed <- struct{}{}:
	default:
	}
}

func (c *cluster) AddNode(node *Node) *Node {
	c.mu.Lock()
	defer c.mu.Unlock()
	defer c.Notify()

	if exists, ok := c.nodes[node.ProviderID()]; ok {
		exists.Update(&node.node)
		return exists
	}

	c.nodes[node.ProviderID()] = node

	// Pods may have been seen before this node (the informers run concurrently),
	// so attach any already-known pods scheduled onto it
	for _, p := range c.pods {
		if p.IsScheduled() && p.NodeName() == node.Name() {
			node.AddPod(p)
		}
	}
	return node
}

func (c *cluster) GetNode(providerID string) (*Node, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	n, ok := c.nodes[providerID]
	return n, ok
}

func (c *cluster) GetNodes() []*Node {
	c.mu.RLock()
	defer c.mu.RUnlock()

	nodes := slices.Collect(maps.Values(c.nodes))
	slices.SortFunc(nodes, func(a, b *Node) int {
		return strings.Compare(a.Name(), b.Name())
	})
	return nodes
}

type clusterStats struct {
	Nodes             int
	AllocatedCpu      float64 // cores requested by the daemonset pods
	AllocatableCpu    float64
	AllocatedMemory   float64 // bytes requested by the daemonset pods
	AllocatableMemory float64
	AvgCpuRatio       float64 // mean of the per-node ratios
	AvgMemoryRatio    float64
}

func (c *cluster) Stats() clusterStats {
	nodes := c.GetNodes()

	stats := clusterStats{Nodes: len(nodes)}
	for _, n := range nodes {
		stats.AllocatedCpu += n.AllocatedCpu()
		stats.AllocatableCpu += n.AllocatableCpu()
		stats.AllocatedMemory += n.MemoryAllocated()
		stats.AllocatableMemory += n.AllocatableMemory()
		stats.AvgCpuRatio += n.CpuRatio()
		stats.AvgMemoryRatio += n.MemoryRatio()
	}

	if stats.Nodes > 0 {
		stats.AvgCpuRatio = stats.AvgCpuRatio / float64(stats.Nodes)
		stats.AvgMemoryRatio = stats.AvgMemoryRatio / float64(stats.Nodes)
	}
	return stats
}

func (c *cluster) DeleteNode(providerID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, ok := c.nodes[providerID]
	if !ok {
		return
	}
	var podsToDelete []objectKey
	for k, p := range c.pods {
		if p.NodeName() == n.node.Name {
			podsToDelete = append(podsToDelete, k)
		}
	}
	for _, k := range podsToDelete {
		delete(c.pods, k)
	}
	delete(c.nodes, providerID)
	c.Notify()
}

func (c *cluster) GetNodeByName(name string) (*Node, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, n := range c.nodes {
		if n.Name() == name {
			return n, true
		}
	}
	return nil, false
}

func (c *cluster) AddPod(pod *Pod) (totalPods int) {
	defer c.Notify() // deferred so the early return below still repaints

	c.mu.Lock()
	c.pods[objectKey{namespace: pod.Namespace(), name: pod.Name()}] = pod
	totalPods = len(c.pods)
	c.mu.Unlock()

	if !pod.IsScheduled() {
		return
	}
	n, ok := c.GetNodeByName(pod.NodeName())
	if !ok {
		return
	}
	n.AddPod(pod)
	return
}

func (c *cluster) GetPod(namespace, name string) (*Pod, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	p, exists := c.pods[objectKey{namespace: namespace, name: name}]
	return p, exists
}

func (c *cluster) DeletePod(namespace, name string) {
	defer c.Notify()

	p, ok := c.GetPod(namespace, name)
	if ok && p.IsScheduled() {
		n, ok := c.GetNodeByName(p.NodeName())
		if ok {
			n.DeletePod(namespace, name)
		}
	}

	c.mu.Lock()
	delete(c.pods, objectKey{namespace: namespace, name: name})
	c.mu.Unlock()
}

func NewCluster() *cluster {
	return &cluster{
		nodes:   make(map[string]*Node),
		pods:    make(map[objectKey]*Pod),
		changed: make(chan struct{}, 1),
	}
}
