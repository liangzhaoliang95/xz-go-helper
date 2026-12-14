import json
import os
import re
import subprocess
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VERSION_FILE = ROOT / "version.json"


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT, text=True).strip()


def create_tag(tag, commit):
    git("tag", "-a", tag, "-m", f"xz-go-helper {tag}", commit)
    print(f"已创建本地标签 {tag}")


def publish(remote, branch, tag):
    tag_ref = f"refs/tags/{tag}"
    git("merge-base", "--is-ancestor", f"{tag_ref}^{{commit}}", branch)
    git("push", "--atomic", "--", remote, branch, tag_ref)
    print(f"已发布 {tag}，可通过 go get 安装。")


def release():
    if git("status", "--porcelain", "--untracked-files=no"):
        raise SystemExit("请先提交工作区中的改动，再运行 make tag。")
    git("ls-files", "--error-unmatch", "version.json")

    original = VERSION_FILE.read_bytes()
    try:
        data = json.loads(original)
    except ValueError as error:
        raise SystemExit(f"无法读取 version.json：{error}") from None
    version = data.get("version") if isinstance(data, dict) else None
    if not isinstance(version, str) or not re.fullmatch(r"(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)", version):
        raise SystemExit("version.json 中的 version 必须采用 X.Y.Z 格式。")

    branch = git("symbolic-ref", "HEAD")
    remote = os.environ.get("RELEASE_REMOTE") or "origin"
    current_tag = f"v{version}"
    current_ref = f"refs/tags/{current_tag}"
    major, minor, patch = version.split(".")
    next_version = f"{major}.{minor}.{int(patch) + 1}"
    tag = f"v{next_version}"
    next_ref = f"refs/tags/{tag}"
    remote_refs = git("ls-remote", "--refs", "--", remote, current_ref, next_ref)
    remote_tags = {ref: oid for oid, ref in (line.split() for line in remote_refs.splitlines())}

    if git("tag", "--list", current_tag):
        if current_ref not in remote_tags:
            publish(remote, branch, current_tag)
            return
        if git("rev-parse", current_ref) != remote_tags[current_ref]:
            raise SystemExit(f"本地与远端的 {current_tag} 标签指向不同对象，请检查后重试。")
    elif current_ref not in remote_tags:
        commit = git("log", "-1", "--format=%H", "--", "version.json")
        if git("show", "-s", "--format=%s", commit) == f"chore: Release {current_tag}":
            create_tag(current_tag, commit)
            publish(remote, branch, current_tag)
            return

    if next_ref in remote_tags or git("tag", "--list", tag):
        raise SystemExit(f"标签 {tag} 已存在，请检查 version.json。")

    data["version"] = next_version
    try:
        VERSION_FILE.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        git("commit", "--only", "-m", f"chore: Release {tag}", "--", "version.json")
    except (OSError, subprocess.CalledProcessError):
        VERSION_FILE.write_bytes(original)
        raise

    create_tag(tag, "HEAD")
    publish(remote, branch, tag)


if __name__ == "__main__":
    lock = ROOT / git("rev-parse", "--git-common-dir") / "xz-go-helper-tag.lock"
    try:
        lock.mkdir()
    except FileExistsError:
        raise SystemExit(f"已锁定版本操作：{lock}") from None

    try:
        release()
    finally:
        lock.rmdir()
