package main

import (
	"context"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
)

type Controller struct {
	m            *nodesModel
	clientset    *kubernetes.Clientset
	nodeSelector labels.Selector
}

func (c *Controller) Start(ctx context.Context) {
	c.startNodeWatcher(ctx)
	c.startPodWatch(ctx)
}

func (c *Controller) startNodeWatcher(ctx context.Context) {
	nodeWatchList := cache.NewFilteredListWatchFromClient(c.clientset.CoreV1().RESTClient(), "nodes",
		corev1.NamespaceAll, func(options *metav1.ListOptions) {
			options.LabelSelector = c.nodeSelector.String()
		})

	_, nodeController := cache.NewInformerWithOptions(
		cache.InformerOptions{
			ListerWatcher: nodeWatchList,
			ObjectType:    &corev1.Node{},
			Handler: cache.ResourceEventHandlerFuncs{
				AddFunc: func(obj any) {
					node := NewNode(obj.(*corev1.Node))
					if node.ProviderID() == "" {
						return
					}
					c.m.cluster.AddNode(node)
				},
				DeleteFunc: func(obj any) {
					c.m.cluster.DeleteNode(obj.(*corev1.Node).Spec.ProviderID)
				},
				UpdateFunc: func(oldObj, newObj any) {
					n := newObj.(*corev1.Node)
					if !n.DeletionTimestamp.IsZero() && len(n.Finalizers) == 0 {
						c.m.cluster.DeleteNode(n.Spec.ProviderID)
					} else {
						node, ok := c.m.cluster.GetNode(n.Spec.ProviderID)
						if ok {
							node.Update(n)
							c.m.cluster.Notify() // signal re-render
						}
					}
				},
			},
			ResyncPeriod: 0 * time.Second,
		},
	)

	go nodeController.Run(ctx.Done())
}

func (c *Controller) startPodWatch(ctx context.Context) {
	podWatchList := cache.NewListWatchFromClient(c.clientset.CoreV1().RESTClient(), "pods", corev1.NamespaceAll, fields.Everything())

	_, podController := cache.NewInformerWithOptions(cache.InformerOptions{
		ListerWatcher: podWatchList,
		ObjectType:    &corev1.Pod{},
		Handler: cache.FilteringResourceEventHandler{
			FilterFunc: func(obj any) bool {
				pod, ok := obj.(*corev1.Pod)
				if !ok {
					return false
				}
				owner := metav1.GetControllerOf(pod)
				return owner != nil && owner.Kind == "DaemonSet"
			},
			Handler: cache.ResourceEventHandlerFuncs{
				AddFunc: func(obj any) {
					p := obj.(*corev1.Pod)
					if !isTerminalPod(p) {
						c.m.cluster.AddPod(NewPod(p))
					}
				},
				DeleteFunc: func(obj any) {
					p := ignoreDeletedFinalStateUnknown(obj).(*corev1.Pod)
					c.m.cluster.DeletePod(p.Namespace, p.Name)
				},
				UpdateFunc: func(oldObj, newObj any) {
					p := newObj.(*corev1.Pod)
					if isTerminalPod(p) {
						c.m.cluster.DeletePod(p.Namespace, p.Name)
					} else {
						pod, ok := c.m.cluster.GetPod(p.Namespace, p.Name)
						if !ok {
							c.m.cluster.AddPod(NewPod(p))
						} else {
							pod.Update(p)
							c.m.cluster.AddPod(pod)
						}
					}
				},
			},
		},
		ResyncPeriod: 0 * time.Second,
	})

	go podController.Run(ctx.Done())
}

func NewController(m *nodesModel, clientset *kubernetes.Clientset, nodeSelector labels.Selector) *Controller {
	return &Controller{
		m:            m,
		clientset:    clientset,
		nodeSelector: nodeSelector,
	}
}

// isTerminalPod returns true if the pod is deleting or in a terminal state
func isTerminalPod(p *corev1.Pod) bool {
	if !p.DeletionTimestamp.IsZero() {
		return true
	}
	switch p.Status.Phase {
	case corev1.PodSucceeded, corev1.PodFailed:
		return true
	}
	return false
}

// This is copied from eks-node-viewer.
// I don't know exactly why it's there, but I assume there is a good reason.
func ignoreDeletedFinalStateUnknown(obj any) any {
	if obj, ok := obj.(cache.DeletedFinalStateUnknown); ok {
		return obj.Obj
	}
	return obj
}
