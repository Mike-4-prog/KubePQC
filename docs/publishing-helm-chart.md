# Release KubePQC

The [release workflow](../.github/workflows/release.yml) publishes the
scanner image and Helm chart to GHCR when a maintainer pushes a `v*` tag.
It does not sign artifacts or write release notes.

## Prepare the release

1. Edit [version.txt](../version.txt) once. Choose an unused version such as
   `1.2.3` without the `v`. Install the [docs dependencies](../CONTRIBUTING.md#update-the-docs)
   and run `make sync-version`. This updates chart metadata, install commands,
   the local image example and the generated site. Commit those changes together.
   For a separate local website checkout, use `make sync-version WEB_DIR=../kubepqc-web`
   and verify with `make check-version WEB_DIR=../kubepqc-web`. The website
   changes stay local. Publish them separately after both packages are available.
2. Run the [project checks](../CONTRIBUTING.md#before-opening-a-pull-request)
   and the commands below. Inspect the packaged image tag, permissions and
   policy CRD. Confirm the default install uses `kubepqc-dashboard` and
   read-only discovery across namespaces. Verify that Secret reads,
   policy writes, admission policies and database storage are off.
3. Rehearse installation, upgrade and rollback in an isolated
   [Minikube lab](../test/integration/minikube/README.md). Check the dashboard
   Service name and test [recovery](storage.md#operation) with bundled history.

```sh
make check-version
make helm-lint
bash charts/kubepqc/tests/render.sh
make package
version="$(tr -d '\r\n' < version.txt)"
helm show chart "dist/kubepqc-$version.tgz"
helm template kubepqc "dist/kubepqc-$version.tgz" --include-crds
```

## Publish and verify

From the reviewed, merged release commit, push the annotated tag.

```sh
version="$(tr -d '\r\n' < version.txt)"
git tag -a "v$version" -m "KubePQC $version"
git push origin "v$version"
```

Wait for the workflow to succeed. Verify that users can pull both the
linux/amd64 and linux/arm64 images and the matching chart.

```sh
docker buildx imagetools inspect "ghcr.io/jasperjumelet/kubepqc:$version"
helm show chart oci://ghcr.io/jasperjumelet/charts/kubepqc --version "$version"
helm show values oci://ghcr.io/jasperjumelet/charts/kubepqc --version "$version"
```

Check the [Artifact Hub listing](https://artifacthub.io/packages/helm/kubepqc/kubepqc).
Verify the [install commands](operator-guide.md#install-with-helm) against the published
chart before publishing the website. The tag must match `version.txt` exactly
with a leading `v`. The workflow never rewrites a tagged commit.
Include upgrade steps, RBAC and CRD changes, verification results and
known limitations in the release notes.

## Before claiming production readiness

Record evidence for each of these checks. A local test alone cannot establish
production readiness.

- Automate clean installs, upgrades and rollback with and without history.
  Test restoring a backup, retention and separation of scan scopes.
- Verify private report access through an authenticated proxy. Test denial
  of anonymous access to reports, history, exports and metrics from another Pod.
- Test egress restrictions on Ingress names and EndpointSlice addresses.
  Review Secret permissions for each tenant.
- Measure CPU, memory, API calls, scan time and report size at 100, 1,000
  and 10,000 paths. Test slow targets, storage limits and partial results.
- Test the exact images on both architectures. Publish checksums, signed
  images, a software bill of materials, dependency reports and immutable
  chart references.
