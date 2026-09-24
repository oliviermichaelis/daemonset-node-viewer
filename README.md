# daemonset-node-viewer

daemonset-node-viewer is a TUI tool to visualize the proportion of Kubernetes node resources allocated by DaemonSet pods within a cluster.
It helps identify potential inefficiencies with node provisioning and DaemonSet sizing.

The tool is heavily inspired by [eks-node-viewer](https://github.com/awslabs/eks-node-viewer) and [k9s](https://github.com/derailed/k9s).

## Installation

### homebrew

```
brew install --cask oliviermichaelis/tap/daemonset-node-viewer
```

## Usage

```
Usage of ./daemonset-node-viewer:
  -context string
        The name of the kubeconfig context to use
  -node-selector string
        Optional node label selector used to filter nodes
```

