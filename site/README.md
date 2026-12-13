# Maintain the KubePQC documentation site

Open `docs/index.html` from a local checkout to read the guides offline.
Keep the `docs` folder together so the images, fonts and other files load.
JavaScript adds search, shell tabs and copy buttons. With JavaScript disabled,
the same guides and commands appear in one continuous document.
External links still need an internet connection.

## Edit the site

- Update [the operator guide](../docs/operator-guide.md) for the direct
  GHCR (OCI) and local Helm installs, first scan, proxy settings and Helm reference.
  Check the published chart and image before changing the version pin.
  Keep its `##` headings in sync with `PAGES` in [build.py](build.py).
- Edit [the tutorial](../docs/tutorial.md) and the other public guides in
  [docs](../docs/) directly. Keep cluster-specific labs in
  [integration tests](../test/integration/minikube/README.md).
  For shell tabs, place a fenced `bash` block
  immediately before its `powershell` equivalent.
- Change the overview and shared layout in [layout.html](layout.html),
  navigation in [build.py](build.py) and icons in [icons.py](icons.py).
- Edit `docs.css` and `docs.js` in [docs/assets](../docs/assets/). Keep
  screenshots, illustrations and fonts there too. Use sample data for screenshots.

## Regenerate and check the page

From the repository root, use Python 3.10 or later and a
[virtual environment](https://docs.python.org/3/library/venv.html).
Create the environment and install dependencies once. Repeat the last two
commands after editing the sources.

On Linux and macOS use Bash. Ubuntu and Debian may need the
`python3-venv` package.

```bash
python3 -m venv site/.venv
site/.venv/bin/python -m pip install -r site/requirements.txt
site/.venv/bin/python site/build.py
site/.venv/bin/python site/build.py --check
```

On Windows use PowerShell.

```powershell
python -m venv site/.venv
./site/.venv/Scripts/python.exe -m pip install -r site/requirements.txt
./site/.venv/Scripts/python.exe site/build.py
./site/.venv/Scripts/python.exe site/build.py --check
```

The build writes `docs/index.html`. The check verifies internal links and
local assets and fails if the generated page is out of date. Preview it
locally and commit it alongside the sources and any changed assets.

## Enable GitHub Pages

Once the site is on `main`, a repository maintainer can enable
[publishing from a branch](https://docs.github.com/en/pages/getting-started-with-github-pages/configuring-a-publishing-source-for-your-github-pages-site#publishing-from-a-branch).

1. Open [Settings → Pages](https://github.com/jasperjumelet/KubePQC/settings/pages).
2. Under **Build and deployment**, set **Source** to **Deploy from a branch**.
3. Select **main** and **/docs**, then click **Save**.

The configured custom domain is `docs.kubepqc.com`. Keep `docs/CNAME`
and `docs/.nojekyll` in place. GitHub Pages serves the files committed to
`main` under `docs/`. No custom GitHub Actions workflow or build step on
GitHub is required.
