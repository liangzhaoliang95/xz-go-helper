import json
import re
import subprocess
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VERSION_FILE = ROOT / "version.json"


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT, text=True).strip()


def create_tag(tag):
    git("tag", "-a", tag, "-m", f"xz-go-helper {tag}")
    print(f"已创建本地标签 {tag}")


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

    current_tag = f"v{version}"
    if git("log", "-1", "--format=%s") == f"chore: Release {current_tag}" and not git("tag", "--list", current_tag):
        create_tag(current_tag)
        return

    major, minor, patch = version.split(".")
    data["version"] = f"{major}.{minor}.{int(patch) + 1}"
    tag = f"v{data['version']}"
    if git("tag", "--list", tag):
        raise SystemExit(f"本地标签 {tag} 已存在，请检查 version.json。")

    try:
        VERSION_FILE.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        git("commit", "--only", "-m", f"chore: Release {tag}", "--", "version.json")
    except (OSError, subprocess.CalledProcessError):
        VERSION_FILE.write_bytes(original)
        raise

    create_tag(tag)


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
