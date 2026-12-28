import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile


def main():
    if len(sys.argv) != 3:
        raise SystemExit("usage: .venv/bin/python scripts/check-sn-code.py /path/to/sn-cli /path/to/sn-code")
    launcher, agent = (str(Path(arg).resolve()) for arg in sys.argv[1:])
    with tempfile.TemporaryDirectory(prefix="sn-cli-sn-code-") as directory:
        root = Path(directory)
        (root / "configs").mkdir()
        (root / "configs" / "code.json").write_text(json.dumps({
            "command": agent,
            "execArgs": ["--print"],
            "env": {"SN_CODE_AGENT_DIR": str(root / "agent")},
        }))
        env = {"HOME": directory, "SN_CLI_HOME": directory, "PATH": os.environ["PATH"], "PI_OFFLINE": "1"}
        def run(*args):
            return subprocess.run([launcher, *args], cwd=root, env=env, text=True, capture_output=True, timeout=20)
        result = run("doctor", "code")
        assert result.returncode == 0, result.stderr
        result = run("code", "--version")
        version = subprocess.run([agent, "--version"], env=env, text=True, capture_output=True, check=True).stdout.strip()
        assert result.returncode == 0 and result.stdout.strip() == version, result.stderr
        result = run("exec", "code", "--", "--help")
        # print 模式把管理提示写到 stderr，stdout 保留给任务结果。
        assert result.returncode == 0 and "sn-code - AI coding assistant" in result.stdout + result.stderr, result.stderr
        result = run("exec", "code", "--", "--no-extensions", "--no-mcp", "--no-session", "--model", "openai/gpt-4.1", "hello")
        assert result.returncode != 0, "missing credentials unexpectedly succeeded"
        assert "API key" in result.stdout + result.stderr, result.stderr
        assert not (root / ".sn").exists()
        assert not (root / ".pi").exists()
    print("sn-cli -> sn-code: executable lookup, argv, help, credential failure and isolation passed")


if __name__ == "__main__":
    main()
