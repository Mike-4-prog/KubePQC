# Platform setup

Choose the computer that will run Docker, Minikube and your terminal.
The Helm installation and three-Service tutorial run in **Bash** on Linux
and macOS or **PowerShell** on Windows. The dashboard works the same way
in a browser on all three platforms.

| Host | Start here | Use these examples |
| --- | --- | --- |
| Ubuntu or Debian | [APT packages](#ubuntu-and-debian) | Bash |
| Fedora, RHEL, Arch, openSUSE or Alpine | [Linux packages](#other-linux-distributions) | Bash |
| macOS on Intel or Apple Silicon | [Homebrew](#macos) | Bash |
| FreeBSD or another Unix host | [Linux VM](#other-unix-systems) | Bash inside the VM |
| Windows | [Windows tools](#windows) | PowerShell 7.4+ |

All paths use **Git**, **Docker with Linux containers**, **kubectl**,
**Helm 3.8+ or 4** and **Minikube**. The Bash tutorial also uses
[**jq**](https://jqlang.org/download/) 1.6+ and **OpenSSL**. The package
commands below include these. Docker builds the console and Go scanner, so
you can skip installing Node.js and Go on the host for both paths.

## Ubuntu and Debian

Install the shell tools from your distribution. Use an account with package
installation rights. Run the rest of the guide as your normal user.

```bash
sudo apt-get update
sudo apt-get install -y bash ca-certificates curl git jq openssl
```

1. Install Docker Engine for [Ubuntu](https://docs.docker.com/engine/install/ubuntu/)
   or [Debian](https://docs.docker.com/engine/install/debian/). If Docker already
   works, keep the current installation. Confirm that your user can run
   `docker info` with the intended local engine.
2. Install [kubectl for Linux](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/)
   and [Helm](https://helm.sh/docs/intro/install/). On Ubuntu with Snap
   enabled, the following is one option for a fresh machine. Skip tools
   you already have. The [kubectl](https://snapcraft.io/kubectl) and
   [Helm](https://snapcraft.io/helm) snaps use classic confinement.

```bash
sudo snap install kubectl --classic
sudo snap install helm --classic
```

3. Follow [Minikube for Linux](https://minikube.sigs.k8s.io/docs/start/)
   and select the stable package for your CPU. Choose `amd64` for
   `x86_64` or `arm64` for `aarch64`. Use `uname -m` to check.
4. Continue to [Check your tools](#check-your-tools).

## Other Linux distributions

Run **only** the block for your distribution. If a package is unavailable
in your enabled repositories, use your distribution's package catalog or
the [jq downloads](https://jqlang.org/download/). Alpine's `apk` example
runs as root for package installation only.

**Fedora and RHEL-family systems** with DNF

```bash
sudo dnf install bash ca-certificates curl git jq openssl
```

**Arch Linux** with Pacman

```bash
sudo pacman -S --needed bash ca-certificates curl git jq openssl
```

**openSUSE** with Zypper

```bash
sudo zypper install bash ca-certificates curl git jq openssl
```

**Alpine Linux** with APK

```bash
apk add bash ca-certificates curl git jq openssl
```

Install a [Docker engine](https://docs.docker.com/engine/install/) supported
by your distribution, [kubectl](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/),
[Helm](https://helm.sh/docs/intro/install/) and
[Minikube](https://minikube.sigs.k8s.io/docs/start/). Pick the Linux build
matching the host CPU. The package list covers shell dependencies only.
Check that the container runtime and Minikube driver work on your host,
especially on minimal distributions. If they do not, use a Linux VM.
Continue to [Check your tools](#check-your-tools).

## macOS

Start [Docker Desktop](https://docs.docker.com/desktop/setup/install/mac-install/)
for your Mac's CPU. With [Homebrew](https://brew.sh/) available, install
the missing command-line tools. If Docker Desktop already provides a
compatible kubectl, omit `kubernetes-cli`.

```bash
brew install git jq openssl@3 kubernetes-cli helm minikube
export PATH="$(brew --prefix openssl@3)/bin:$PATH"
bash
```

The export selects [Homebrew OpenSSL](https://formulae.brew.sh/formula/openssl@3)
for this terminal. Repeat the export in new lab terminals. The final
command starts Bash from zsh. On Apple Silicon keep the Docker build and
Minikube node on the same architecture, normally `linux/arm64`. A forced
`linux/amd64` build can cause an `exec format error`.
Continue to [Check your tools](#check-your-tools).

## Other Unix systems

If the host lacks a supported [Minikube driver](https://minikube.sigs.k8s.io/docs/drivers/)
or Linux container engine, run a Linux VM and follow the
[Ubuntu instructions](#ubuntu-and-debian) inside it. Keep Docker, the Git
checkout, Minikube and both terminals in that VM. This also avoids mixing
BSD utilities with Linux-only tools. Open the dashboard in the VM's
browser, or use SSH local forwarding to the VM's loopback address.

For a headless VM, start the guide's port-forward in the guest first.
On your workstation, replace `user@vm-host` with your SSH destination.
Use one of these commands, keeping the SSH session open.

**Helm installation** on port 8080

```bash
ssh -N -L 127.0.0.1:8080:127.0.0.1:8080 user@vm-host
```

**Tutorial** on port 18081

```bash
ssh -N -L 127.0.0.1:18081:127.0.0.1:18081 user@vm-host
```

Use the same loopback URL as in the guide. Stop the SSH connection with
Ctrl+C. Keep the dashboard bound to loopback because it has no login.

## Windows

Use [PowerShell 7.4+](https://learn.microsoft.com/en-us/powershell/scripting/install/installing-powershell-on-windows),
[Git](https://git-scm.com/downloads/win), [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/)
in Linux container mode, [kubectl](https://kubernetes.io/docs/tasks/tools/install-kubectl-windows/),
[Helm](https://helm.sh/docs/intro/install/) and
[Minikube](https://minikube.sigs.k8s.io/docs/start/). Open a fresh
PowerShell terminal after installation. The PowerShell tutorial builds
its test certificates with .NET and reads JSON with PowerShell.

For a Linux environment in WSL 2, follow the Linux steps inside the same
distribution, including kubectl and Minikube. Verify Docker integration
there. Keep both terminals in the same environment.

## Check your tools

Start Docker. In a Linux terminal running `sh`, `dash` or `zsh`, enter
`bash` first. Choose the **Bash** or **PowerShell** tab in the guide.
The site remembers your choice. When reading Markdown, use only the
block matching your shell.

```bash
bash --version
git --version
docker info --format '{{.OSType}}/{{.Architecture}}'
kubectl version --client
helm version --short
minikube version
jq --version
openssl version
```
```powershell
$PSVersionTable.PSVersion
git --version
docker info --format '{{.OSType}}/{{.Architecture}}'
kubectl version --client
helm version --short
minikube version
```

Expect a version for each installed tool and `linux/` followed by the
Docker server architecture. Fix any missing tool or Docker permission
error before continuing. Use a [kubectl version compatible with your API
server](https://kubernetes.io/releases/version-skew-policy/#kubectl).

Prepare an **isolated, running** [Minikube cluster](https://minikube.sigs.k8s.io/docs/start/)
using the default profile and [Docker driver](https://minikube.sigs.k8s.io/docs/drivers/docker/).
Use the same user and terminal environment for Docker, Helm and kubectl.
Check the active context in **each** terminal.

```bash
kubectl config current-context
```
```powershell
kubectl config current-context
```

Continue only when the exact output is `minikube`. Stop on any other
context or an error. Choose one path from here.

- [Install with Helm](operator-guide.md#2-get-the-source) to inspect existing Services.
- [Run the tutorial](tutorial.md) for a disposable three-Service namespace.
  It creates its own Helm release.
- [Test service meshes](service-mesh.md) for proxy-to-proxy evidence.
  This separate integration test has additional requirements.
