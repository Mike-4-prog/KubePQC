# Helm and kubectl setup

If both tools are already configured for your cluster, go straight to
[Install with Helm](operator-guide.md#install-with-helm). You can use
an existing Kubernetes cluster from any of these systems.

| System | Install kubectl | Install Helm 3.8 or later |
| --- | --- | --- |
| macOS | [macOS instructions](https://kubernetes.io/docs/tasks/tools/install-kubectl-macos/) | [Helm for macOS](https://helm.sh/docs/intro/install/#from-homebrew-macos) |
| Linux | [Linux instructions](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/) | [Helm for Linux](https://helm.sh/docs/intro/install/) |
| Windows | [Windows instructions](https://kubernetes.io/docs/tasks/tools/install-kubectl-windows/) | [Helm for Windows](https://helm.sh/docs/intro/install/) |

## Check your tools

Open a terminal or PowerShell and run

```sh
helm version --short
kubectl version --client
kubectl config current-context
```

Check that the context matches the cluster you intend to use. If it is
missing or unexpected, follow your cluster provider's access instructions
before continuing. Helm needs access to `ghcr.io` to pull the chart, and
the cluster needs access to the scanner image.

[Install KubePQC and open the dashboard](operator-guide.md#install-with-helm).
