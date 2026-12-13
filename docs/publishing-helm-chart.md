# Publishing the Helm chart

This page is for maintainers. To install the published release, follow the
[OCI install guide](operator-guide.md#install-from-ghcr-using-oci). Published charts use OCI in GitHub
Container Registry. A consumer needs the image and chart from the same
release.

## Prepare a release

1. Choose a new SemVer version. Synchronize [`version.txt`](../version.txt),
   `version` and `appVersion` in [Chart.yaml](../charts/kubepqc/Chart.yaml),
   and the `release-version` comments in [README.md](../README.md) and
   the [chart README](../charts/kubepqc/README.md). Update badges, example
   tags and installation instructions together.
2. Run the [CI checks](../.github/workflows/ci.yml) and review the
   [release gates](../ROADMAP.md). Check that the release workflow can
   publish packages for this repository. Do not reuse a published version.
3. Build the package locally and review the rendered permissions, pull
   settings and image reference. Run from the repository root in Bash.

```bash
make check-version
make helm-lint
bash charts/kubepqc/tests/render.sh
make package
version="$(tr -d '\r\n' < version.txt)"
helm show chart "dist/kubepqc-$version.tgz"
helm template kubepqc "dist/kubepqc-$version.tgz" --include-crds
```

## Publish and verify

After the reviewed release commit is merged, a maintainer pushes its
annotated tag. Run these commands only from the intended release commit.

```bash
version="$(tr -d '\r\n' < version.txt)"
git tag -a "v$version" -m "KubePQC $version"
git push origin "v$version"
```

The [release workflow](../.github/workflows/release.yml) checks the tag
against `version.txt`, builds and pushes the linux/amd64 and linux/arm64
image, then packages and pushes the chart. It does not create GitHub
release notes or sign the artifacts. Document the verification evidence
actually available for the tag.

Wait for the workflow to succeed. Confirm both packages have the intended
visibility and can be retrieved by the intended consumers.

```bash
docker buildx imagetools inspect "ghcr.io/jasperjumelet/kubepqc:$version"
helm show chart oci://ghcr.io/jasperjumelet/charts/kubepqc --version "$version"
helm show values oci://ghcr.io/jasperjumelet/charts/kubepqc --version "$version"
```

Check that the default install creates `kubepqc-dashboard`, stays in one
namespace and installs no CRDs, Secret permissions or admission policies.
With bundled history, check `kubepqc-postgres` and the retained claim on
upgrade. Rehearse a Minikube installation using the
[repository guard](../AGENTS.md). Test the [installation](operator-guide.md#install-with-helm)
with the candidate version and explicit Minikube context flags. Update
the OCI version, Service names and port-forward commands in both READMEs,
the operator guide and the storage guide together. Drop `--skip-crds` once
the published chart leaves policy definitions out of the default install.
Publish release notes with upgrade steps,
RBAC changes, CRD migration guidance and known limitations. Verify the
[Artifact Hub listing](https://artifacthub.io/packages/helm/kubepqc/kubepqc)
once indexed.

## Artifact Hub tracking warnings

[Artifact Hub indexes the OCI chart](https://artifacthub.io/docs/topics/repositories/helm-charts/#oci-support).
Helm downloads it directly from GHCR. If tracking fails, check the version
with `helm show chart` above and open the repository's tracking errors log
in Artifact Hub. The registered URL should include the chart name,
`oci://ghcr.io/jasperjumelet/charts/kubepqc`. A successful pull verifies
registry access. The warning clears after Artifact Hub processes the
repository successfully.
