#!/usr/bin/env python3
"""
OLD-MONKEY MCP Server 


"""

import os
import subprocess
import sys
from pathlib import Path


def test_imports():
    """"""
    print("===  ===")

    try:
        # 
        import mcp

        print("✓ mcp ")

        import requests

        print("✓ requests ")

        # 
        import old_monkey_mcp_server

        print("✓ old_monkey_mcp_server ")

        # 
        from old_monkey_mcp_server import OldMonkeyClient, run

        print("✓ OldMonkeyClient  run ")

        # 
        import main

        print("✓ main ")

        return True

    except ImportError as e:
        print(f"✗ : {e}")
        return False


def test_environment():
    """"""
    print("\n===  ===")

    base_url = os.getenv("OLD_MONKEY_BASE_URL")
    api_key = os.getenv("OLD_MONKEY_API_KEY")

    print(f"OLD_MONKEY_BASE_URL: {base_url or ' ()'}")
    print(f"OLD_MONKEY_API_KEY: {'' if api_key else ''}")

    if not base_url:
        print(":  OLD_MONKEY_BASE_URL")

    if not api_key:
        print(":  OLD_MONKEY_API_KEY")

    return True


def test_client_creation():
    """"""
    print("\n===  ===")

    try:
        from old_monkey_mcp_server import OldMonkeyClient

        base_url = os.getenv("OLD_MONKEY_BASE_URL", "http://localhost:8080/api/v1")
        api_key = os.getenv("OLD_MONKEY_API_KEY", "test_key")

        client = OldMonkeyClient(base_url, api_key)
        print("✓ OldMonkeyClient ")

        # 
        assert client.base_url == base_url
        assert client.api_key == api_key
        print("✓ ")

        return True

    except Exception as e:
        print(f"✗ : {e}")
        return False


def test_file_structure():
    """"""
    print("\n===  ===")

    required_files = [
        "__init__.py",
        "main.py",
        "run_server.py",
        "old_monkey_mcp_server.py",
        "requirements.txt",
        "setup.py",
        "pyproject.toml",
        "README.md",
        "INSTALL.md",
        "LICENSE",
        "MANIFEST.in",
    ]

    missing_files = []
    for file in required_files:
        if Path(file).exists():
            print(f"✓ {file}")
        else:
            print(f"✗ {file} ()")
            missing_files.append(file)

    if missing_files:
        print(f": {missing_files}")
        return False

    print("✓ ")
    return True


def test_entry_points():
    """"""
    print("\n===  ===")

    #  main.py 
    try:
        result = subprocess.run(
            [sys.executable, "main.py", "--help"],
            capture_output=True,
            text=True,
            timeout=10,
        )
        if result.returncode == 0:
            print("✓ main.py --help ")
        else:
            print(f"✗ main.py --help : {result.stderr}")
            return False
    except subprocess.TimeoutExpired:
        print("✗ main.py --help ")
        return False
    except Exception as e:
        print(f"✗ main.py --help : {e}")
        return False

    # 
    try:
        result = subprocess.run(
            [sys.executable, "main.py", "--check-only"],
            capture_output=True,
            text=True,
            timeout=10,
        )
        if result.returncode == 0:
            print("✓ main.py --check-only ")
        else:
            print(f"✗ main.py --check-only : {result.stderr}")
            return False
    except subprocess.TimeoutExpired:
        print("✗ main.py --check-only ")
        return False
    except Exception as e:
        print(f"✗ main.py --check-only : {e}")
        return False

    return True


def test_package_installation():
    """ ()"""
    print("\n===  ===")

    try:
        # 
        result = subprocess.run(
            [sys.executable, "setup.py", "check"],
            capture_output=True,
            text=True,
            timeout=30,
        )

        if result.returncode == 0:
            print("✓ setup.py ")
        else:
            print(f"✗ setup.py : {result.stderr}")
            return False

    except subprocess.TimeoutExpired:
        print("✗ setup.py ")
        return False
    except Exception as e:
        print(f"✗ setup.py : {e}")
        return False

    return True


def main():
    """"""
    print("OLD-MONKEY MCP Server ")
    print("=" * 50)

    tests = [
        ("", test_imports),
        ("", test_environment),
        ("", test_client_creation),
        ("", test_file_structure),
        ("", test_entry_points),
        ("", test_package_installation),
    ]

    passed = 0
    total = len(tests)

    for test_name, test_func in tests:
        try:
            if test_func():
                passed += 1
            else:
                print(f": {test_name}")
        except Exception as e:
            print(f": {test_name} - {e}")

    print("\n" + "=" * 50)
    print(f": {passed}/{total} ")

    if passed == total:
        print("✓ ！。")
        return True
    else:
        print("✗ ，。")
        return False


if __name__ == "__main__":
    success = main()
    sys.exit(0 if success else 1)
