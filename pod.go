package main

import (
	"sync"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	helperResource "k8s.io/component-helpers/resource"
)

type Pod struct {
	mu  sync.RWMutex
	pod corev1.Pod
}

func (p *Pod) Namespace() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.pod.Namespace
}

func (p *Pod) Name() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.pod.Name
}

func (p *Pod) NodeName() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.pod.Spec.NodeName
}

func (p *Pod) IsScheduled() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.pod.Spec.NodeName != ""
}

func (p *Pod) Update(pod *corev1.Pod) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pod = *pod

}

func (p *Pod) requested() corev1.ResourceList {
	p.mu.RLock()
	defer p.mu.RUnlock()
	requested := helperResource.PodRequests(&p.pod, helperResource.PodResourcesOptions{
		SkipPodLevelResources:       false,
		SkipContainerLevelResources: false,
	})
	requested[corev1.ResourcePods] = resource.MustParse("1")
	return requested
}

func (p *Pod) limits() corev1.ResourceList {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return helperResource.PodLimits(&p.pod, helperResource.PodResourcesOptions{
		SkipPodLevelResources:       false,
		SkipContainerLevelResources: false,
	})
}

func NewPod(p *corev1.Pod) *Pod {
	return &Pod{
		pod: *p,
	}
}
