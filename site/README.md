# Maintain the KubePQC documentation site

Open `docs/index.html` from a local checkout to read the guides offline.
Keep the `docs` folder together so the images, fonts and other files load.
JavaScript adds search, shell tabs and copy buttons. With JavaScript disabled,
the same guides and both sets of commands appear in one continuous document.
External links still need an internet connection.

## Edit the site

- Update [the operator guide](../docs/operator-guide.md) for installation,
  the dashboard tour, remediation, Helm values and troubleshooting.
  Keep its `##` headings in sync with `PAGES` in [build.py](build.py).
- Edit [the tutorial](../docs/tutorial.md) and the other Markdown guides in
  [docs](../docs/) directly. For shell tabs, place a fenced `bash` block
  immediately before its `powershell` equivalent.
- Change the overview and shared layout in [layout.html](layout.html),
  navigation in [build.py](build.py) and icons in [icons.py](icons.py).
- Edit `docs.css` and `docs.js` in [docs/assets](../docs/assets/). Keep
  screenshots, illustrations and fonts there too. Use sample data for screenshots.

## Regenerate and check the page

From the repository root, use Python 3.10 or later. Install the dependencies
once per environment.

```sh
python -m pip install -r site/requirements.txt
python site/build.py
python site/build.py --check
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

After the first successful deployment, the expected address is
[jasperjumelet.github.io/KubePQC/](https://jasperjumelet.github.io/KubePQC/).
Keep `docs/.nojekyll` in place. GitHub Pages serves the files committed to
`main` under `docs/`. No custom GitHub Actions workflow or build step on
GitHub is required.
