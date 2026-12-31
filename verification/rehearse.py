"""Run the local parts of the two Pages jobs in a disposable directory."""
from contextlib import contextmanager
from functools import partial
from hashlib import sha256
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from tempfile import TemporaryDirectory
from threading import Thread
import os
import shutil
import subprocess

root = Path(__file__).resolve().parents[1]
if (root / "astro.config.mjs").is_file():
    root = root.parent
env = dict(os.environ, ASTRO_TELEMETRY_DISABLED="1", SITE_URL="https://journal.test")


def run(folder, *args, failure=None):
    if args[0] == "npm" and os.name == "nt":
        args = (shutil.which("npm.cmd") or "npm.cmd", *args[1:])
    p = subprocess.run(args, cwd=folder, env=env, capture_output=True,
                       encoding="utf-8", errors="replace")
    if failure:
        assert p.returncode and failure in (p.stdout+p.stderr), p.stdout+p.stderr
    elif p.returncode:
        raise RuntimeError(p.stdout+p.stderr)
    return p.stdout.strip()


def snapshot(folder, label):
    run(folder, "git", "add", ".")
    run(folder, "git", "-c", "user.name=Fixture", "-c", "user.email=test@example.invalid",
        "commit", "-qm", label)
    return run(folder, "git", "rev-parse", "HEAD")


def tree(folder):
    return {str(f.relative_to(folder)): sha256(f.read_bytes()).hexdigest()
            for f in folder.rglob("*") if f.is_file()}


@contextmanager
def local_assets(folder):
    handler = partial(SimpleHTTPRequestHandler, directory=str(folder))
    with ThreadingHTTPServer(("127.0.0.1", 0), handler) as server:
        env["ASSET_BASE"] = f"http://127.0.0.1:{server.server_port}/content/assets"
        Thread(target=server.serve_forever, daemon=True).start()
        try:
            yield
        finally:
            server.shutdown()


def rehearse(work):
    site, content = work/"site", work/"content"
    for folder in [site, content]:
        shutil.copytree(root/folder.name, folder, ignore=shutil.ignore_patterns(
            ".git", ".astro", "node_modules", "asset-dist", "dist", ".env*"))
        run(folder, "git", "init", "-q", "-b", "main")
    run(site, "npm", "ci", "--no-audit", "--no-fund")
    site_sha = snapshot(site, "site")
    current = work/"active"
    assets = work/"remote/content/assets"
    assets.parent.mkdir(parents=True)
    article = content/"entries/pca-geometry"
    image = article/"assets/pca.png"
    original = image.read_bytes()

    def build(revision):
        run(content, "git", "checkout", "-q", "--detach", revision)
        assert run(content, "git", "rev-parse", "HEAD") == revision
        assert run(site, "git", "rev-parse", "HEAD") == site_sha
        if (site/"asset-dist").exists():
            shutil.rmtree(site/"asset-dist")
        run(site, "npm", "run", "assets")
        staged = work/"stage"
        shutil.copytree(site/"asset-dist", staged)
        if (content/"retained-assets").exists():
            shutil.copytree(content/"retained-assets", staged, dirs_exist_ok=True)
        if assets.exists():
            shutil.rmtree(assets)
        staged.rename(assets)
        run(site, "npm", "run", "build")
        assert not list((site/"dist").rglob("pca.*.png"))

    def publish():
        run(site, "node", "scripts/check-release.js", "--remote")
        if current.exists():
            shutil.rmtree(current)
        shutil.copytree(site/"dist", current)

    first = snapshot(content, "A")
    build(first)
    publish()
    expected = tree(current)
    old = next((assets/"pca-geometry").glob("*.png"))
    print("A published", first, flush=True)
    shutil.copytree(assets, content/"retained-assets")
    shutil.copyfile(content/"entries/finite-groups/assets/group.png", image)
    second = snapshot(content, "B")
    build(second)
    assert old.read_bytes() == original
    new = next(file for file in (assets/"pca-geometry").glob("*.png") if file != old)
    correct = new.read_bytes()
    new.unlink()
    for broken in [None, b"wrong data"]:
        if broken:
            new.write_bytes(broken)
        run(site, "node", "scripts/check-release.js", "--remote", failure="远程附件缺失或版本不一致")
        assert tree(current) == expected
    print("404 and digest mismatch blocked; A unchanged", flush=True)
    new.write_bytes(correct)
    publish()
    assert tree(current) != expected
    print("B published; A attachments retained", second, flush=True)
    run(content, "git", "checkout", "-q", "--detach", first)
    shutil.rmtree(site/"asset-dist")
    run(site, "npm", "run", "build")
    publish()
    assert tree(current) == expected and new.read_bytes() == correct
    print("A restored byte for byte; B attachments still available", flush=True)


with TemporaryDirectory(prefix="kanxe-pages-") as folder:
    with local_assets(Path(folder)/"remote"):
        rehearse(Path(folder))

