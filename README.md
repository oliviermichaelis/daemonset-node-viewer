# daemonset-node-viewer

daemonset-node-viewer is a TUI tool to visualize the proportion of Kubernetes node resources allocated by DaemonSet pods within a cluster.
It helps identify potential inefficiencies with node provisioning and DaemonSet sizing.

![Screenshot of the daemonset-node-viewer tool](./docs/static/dnv-screenshot.png)

The tool is heavily inspired by [eks-node-viewer](https://github.com/awslabs/eks-node-viewer) and [k9s](https://github.com/derailed/k9s).

## Installation

### Homebrew

```sh
brew install --cask oliviermichaelis/tap/daemonset-node-viewer
```

### Manual

Download the latest prebuilt binary from the [releases](https://github.com/oliviermichaelis/daemonset-node-viewer/releases) or build it manually locally with:

```sh
go install github.com/oliviermichaelis/daemonset-node-viewer@latest

```

## Usage

```
Usage of ./daemonset-node-viewer:
  -context string
        The name of the kubeconfig context to use
  -node-selector string
        Optional node label selector used to filter nodes
```

Use the `?` key to display the full list of available keyboard shortcuts.

